//go:build mage

package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"github.com/dmikalova/project-standards/testdb"
	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

// UI holds the browser checks of the puzzle page.
type UI mg.Namespace

// Check builds the site, starts it on a free port against a throwaway
// Postgres with db/schema.hcl applied (testdb), and runs the
// uicheck module in headless Chrome at a desk width and a phone width. It
// plays a full game and a lost game. The screenshots go to tmp/ui. It needs
// Chrome and Docker, so it is not part of ci:check.
func (UI) Check() error {
	tdb, err := testdb.Start(context.Background(), testdb.Options{Schema: "keyforge_chains"})
	if err != nil {
		return err
	}

	defer tdb.Stop()

	db := tdb.URL

	bin := "tmp/ui/keyforge-chains"
	if err := sh.RunV("go", "build", "-o", bin, "./cmd/keyforge-chains"); err != nil {
		return err
	}

	secrets := filepath.Join("tmp", "ui", "config.json")
	cfg := fmt.Sprintf(`{"DATABASE_URL_TRANSACTION": %q}`, db)

	if err := os.WriteFile(secrets, []byte(cfg), 0o600); err != nil {
		return err
	}

	port, err := freePort()
	if err != nil {
		return err
	}

	srv := exec.Command(bin, "-secrets", secrets)
	srv.Env = append(os.Environ(), "PORT="+strconv.Itoa(port))
	srv.Stderr = os.Stderr

	if err := srv.Start(); err != nil {
		return err
	}

	defer func() { _ = srv.Process.Kill() }()

	base := "http://localhost:" + strconv.Itoa(port)
	if err := waitUp(base + "/health"); err != nil {
		return err
	}

	out, err := os.Getwd()
	if err != nil {
		return err
	}

	return sh.RunV(
		"go",
		"-C",
		"uicheck",
		"run",
		".",
		"-base",
		base,
		"-db",
		db,
		"-out",
		out+"/tmp/ui",
	)
}

// Theme builds the theme files from theme/themes.json, a copy of the
// keyforge.cards themes, with mklv-ui.
func Theme() error {
	return sh.RunV(
		"go",
		"run",
		"github.com/dmikalova/mklv-ui/cmd/mklv-theme@v0.6.0",
		"build",
		"theme/themes.json",
	)
}

// freePort returns a TCP port that no program listens on.
func freePort() (int, error) {
	l, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		return 0, err
	}

	defer func() { _ = l.Close() }()

	addr, ok := l.Addr().(*net.TCPAddr)
	if !ok {
		return 0, errors.New("no TCP address")
	}

	return addr.Port, nil
}

// waitUp waits until the URL answers 200, for up to 60 seconds. The server
// loads the card data before it listens.
func waitUp(u string) error {
	for range 120 {
		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, u, nil)
		if err != nil {
			return err
		}

		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}

		time.Sleep(500 * time.Millisecond)
	}

	return fmt.Errorf("the site did not start: %s", u)
}
