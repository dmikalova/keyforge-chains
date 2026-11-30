package puzzle

import (
	"crypto/rand"
	"strings"
)

// idAlphabet leaves out 0, 1, i, l and o, which read alike on a phone.
const idAlphabet = "23456789abcdefghjkmnpqrstuvwxyz"

// idLength gives 31^8, about 850 billion IDs.
const idLength = 8

// NewID returns a random puzzle ID. This is the board ID of keyforge-bingo.
// It has no dash, so it cannot collide with a day's ID.
func NewID() string {
	// Bytes at or above limit are dropped, so every letter is equally likely.
	limit := byte(256 / len(idAlphabet) * len(idAlphabet))

	var b strings.Builder

	buf := make([]byte, 1)

	for b.Len() < idLength {
		_, _ = rand.Read(buf) // crypto/rand.Read never fails.
		if buf[0] >= limit {
			continue
		}

		b.WriteByte(idAlphabet[int(buf[0])%len(idAlphabet)])
	}

	return b.String()
}

// ValidRandomID reports whether id could be a random puzzle ID.
func ValidRandomID(id string) bool {
	if len(id) != idLength {
		return false
	}

	for _, c := range id {
		if !strings.ContainsRune(idAlphabet, c) {
			return false
		}
	}

	return true
}
