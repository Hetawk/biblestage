package main

import (
	"errors"
	"strings"
	"testing"
)

func TestRedactDatabaseErrorHidesURLCredentials(t *testing.T) {
	databaseURL := "postgresql://reader:my%21secret@db.example:5432/biblestage?sslmode=require"
	err := errors.New("connection failed for " + databaseURL + ": password=my!secret; dial tcp 203.0.113.1:5432: connection refused")

	got := redactDatabaseError(err, databaseURL)
	for _, secret := range []string{
		"reader",
		"my%21secret",
		"my!secret",
		databaseURL,
	} {
		if strings.Contains(got, secret) {
			t.Errorf("redacted error contains %q: %s", secret, got)
		}
	}
	if !strings.Contains(got, "connection refused") {
		t.Errorf("redacted error lost diagnostic detail: %s", got)
	}
}
