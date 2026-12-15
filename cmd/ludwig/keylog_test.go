package main

import (
	"strings"
	"testing"
	"time"
)

func TestKeyLogHooks(t *testing.T) {
	var out strings.Builder
	at := time.Date(2026, 12, 15, 10, 4, 5, 6000, time.FixedZone("AEDT", 11*60*60))
	hooks := keyLogHooks(&out, func() time.Time { return at })

	hooks.BeforeWait()
	hooks.AfterRead(113)

	want := "2026-12-14T23:04:05.000006Z wait\n" +
		"2026-12-14T23:04:05.000006Z key 113\n"
	if out.String() != want {
		t.Errorf("key log is\n%q\nwant\n%q", out.String(), want)
	}
}
