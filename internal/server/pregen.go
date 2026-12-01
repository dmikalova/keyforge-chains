package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"google.golang.org/api/idtoken"

	"github.com/dmikalova/keyforge-chains/internal/puzzle"
	"github.com/dmikalova/keyforge-chains/internal/store"
)

// AheadDays is how many days after today the pregen call keeps stored.
const AheadDays = 5

// TokenValidator checks a Google-signed ID token. idtoken.Validate is the
// real one; tests give a fake.
type TokenValidator func(ctx context.Context, token, audience string) (*idtoken.Payload, error)

// pregen makes and stores the puzzles of today and the next AheadDays days,
// in date order, so the cooldown of each day sees the days before it. Cloud
// Scheduler calls it with an ID token of the app's scheduler account. The
// work runs inside the request, because Cloud Run throttles the CPU after a
// response. A future day stays hidden: the day routes refuse it.
func (s *Server) pregen(w http.ResponseWriter, r *http.Request) {
	if err := s.authorize(r); err != nil {
		s.log.Warn("refuse a pregen call", "error", err)
		http.Error(w, "forbidden", http.StatusForbidden)

		return
	}

	today := s.todayDate()
	made := 0

	for i := 0; i <= AheadDays; i++ {
		d := today.AddDate(0, 0, i)

		existed, err := s.stored(r.Context(), d)
		if err != nil {
			s.fail(w, "check a day before pregen", err, "day", d.Format(puzzle.DateLayout))

			return
		}

		if _, err := s.dayPuzzle(r.Context(), d); err != nil {
			s.fail(w, "pregen a day", err, "day", d.Format(puzzle.DateLayout))

			return
		}

		if !existed {
			made++
		}
	}

	s.log.Info("pregen done", "days", AheadDays+1, "made", made)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]int{"days": AheadDays + 1, "made": made})
}

// stored reports whether the day has a stored puzzle.
func (s *Server) stored(ctx context.Context, d time.Time) (bool, error) {
	_, err := s.loadPuzzle(ctx, d.Format(puzzle.DateLayout))
	if errors.Is(err, store.ErrNotFound) {
		return false, nil
	}

	return err == nil, err
}

// authorize accepts only a Google-signed ID token of the scheduler account,
// as in kestrel. The service is public, so Cloud Run does not check it.
func (s *Server) authorize(r *http.Request) error {
	if s.pregenAccount == "" {
		return errors.New("no scheduler account is configured")
	}

	raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || strings.TrimSpace(raw) == "" {
		return errors.New("no bearer token")
	}

	// The audience is the run.app URL, which the secret cannot hold without
	// a cycle, so the check is on the account.
	p, err := s.validate(r.Context(), raw, "")
	if err != nil {
		return fmt.Errorf("validate the ID token: %w", err)
	}

	// Any Google account can mint a valid token, so the account decides.
	email, _ := p.Claims["email"].(string)
	if email != s.pregenAccount {
		return errors.New("the token belongs to another account")
	}

	if verified, _ := p.Claims["email_verified"].(bool); !verified {
		return errors.New("the token's email is not verified")
	}

	return nil
}
