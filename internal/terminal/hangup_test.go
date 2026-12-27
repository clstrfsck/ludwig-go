package terminal

import (
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// woundUp is what the test windup panics with, as the real one exits.
type woundUp struct{ lostTerminal bool }

// testWindup installs a windup that panics with woundUp, and clears any
// signal and interrupt when the test ends.
func testWindup(t *testing.T) {
	t.Helper()
	old := windup
	OnHangup(func(lostTerminal bool) { panic(woundUp{lostTerminal}) })
	t.Cleanup(func() {
		windup = old
		hangupSignal.Store(0)
		ClearInterrupt()
	})
}

// getKeyWindingUp calls GetKey and returns how it wound up, or fails the
// test if it returned instead.
func getKeyWindingUp(t *testing.T) woundUp {
	t.Helper()
	var got any
	func() {
		defer func() { got = recover() }()
		key := GetKey()
		t.Fatalf("GetKey returned %d instead of winding up", key)
	}()
	require.IsType(t, woundUp{}, got)
	return got.(woundUp)
}

func TestCatchHangups(t *testing.T) {
	for _, tc := range []struct {
		sig  syscall.Signal
		name string
	}{{syscall.SIGHUP, "SIGHUP"}, {syscall.SIGTERM, "SIGTERM"}} {
		t.Run(tc.name, func(t *testing.T) {
			testWindup(t)
			var woken atomic.Bool
			stop := catchHangups(func() { woken.Store(true) }, tc.sig)
			defer stop()

			// The editor must survive the signal, to write out the frames.
			require.NoError(t, syscall.Kill(os.Getpid(), tc.sig))

			assert.Eventually(t, woken.Load, time.Second, time.Millisecond, "the key reader should be woken")
			assert.Equal(t, int32(tc.sig), hangupSignal.Load())
			assert.True(t, Interrupted(), "the command running should be interrupted")
		})
	}
}

func TestGetKeyWindsUp(t *testing.T) {
	t.Run("WhenToldBeforeAKeyIsWanted", func(t *testing.T) {
		testWindup(t)
		term, _ := mockTcell(t, 10, 2)
		old := Use(term)
		t.Cleanup(func() { Use(old) })
		hangupSignal.Store(int32(syscall.SIGHUP))
		Interrupt()

		assert.Equal(t, woundUp{lostTerminal: true}, getKeyWindingUp(t))
	})

	t.Run("OnlyAtTheNextKeyWhenToldWhileWaiting", func(t *testing.T) {
		testWindup(t)
		term, _ := mockTcell(t, 10, 2)
		old := Use(term)
		t.Cleanup(func() { Use(old) })
		go func() {
			for !term.keys.waiting.Load() {
				time.Sleep(time.Millisecond)
			}
			hangupSignal.Store(int32(syscall.SIGTERM))
			Interrupt()
			term.keys.push(0)
		}()

		assert.Equal(t, 0, GetKey(), "the wait ends as an interrupt ends it, so work in hand can be kept")
		assert.Equal(t, woundUp{lostTerminal: false}, getKeyWindingUp(t))
	})

	t.Run("NotWithoutASignal", func(t *testing.T) {
		testWindup(t)
		term, mock := mockTcell(t, 10, 2)
		old := Use(term)
		t.Cleanup(func() { Use(old) })
		mock.SendRaw([]byte("x"))

		assert.Equal(t, int('x'), GetKey())
	})
}

func TestGridWindsUp(t *testing.T) {
	for _, tc := range []struct {
		name string
		tell func(*testing.T, *GridTerminal)
		want woundUp
	}{
		{"WhenTheWindowCloses", func(_ *testing.T, term *GridTerminal) { term.HangUp() }, woundUp{false}},
		{"OnSIGHUP", killWith(syscall.SIGHUP), woundUp{true}},
		{"OnSIGTERM", killWith(syscall.SIGTERM), woundUp{false}},
		{"OnSIGINT", killWith(syscall.SIGINT), woundUp{false}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testWindup(t)
			term, _ := testGrid(10, 2)
			old := Use(term)
			t.Cleanup(func() { Use(old) })
			_, _, err := term.Start()
			require.NoError(t, err)
			defer term.Stop()

			tc.tell(t, term)
			assert.Equal(t, 0, term.ReadKey(), "the wait for a key ends")
			assert.Equal(t, tc.want, getKeyWindingUp(t))
		})
	}
}

func killWith(sig syscall.Signal) func(*testing.T, *GridTerminal) {
	return func(t *testing.T, _ *GridTerminal) {
		require.NoError(t, syscall.Kill(os.Getpid(), sig))
	}
}

func TestUnignoredLeavesOutIgnoredSignals(t *testing.T) {
	signal.Ignore(syscall.SIGUSR1)
	t.Cleanup(func() { signal.Reset(syscall.SIGUSR1) })
	assert.Equal(t, []os.Signal{syscall.SIGUSR2}, unignored(syscall.SIGUSR1, syscall.SIGUSR2))
}
