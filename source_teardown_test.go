package connectorname_test

import (
	"context"
	"runtime"
	"strings"
	"testing"
	"time"

	connectorname "github.com/conduitio/conduit-connector-connectorname"
	sdk "github.com/conduitio/conduit-connector-sdk"
	"github.com/matryer/is"
)

// These tests state the Teardown contract of SDK v0.18.4 for a source. Keep
// them when you replace the stub: they run against whatever NewSource returns,
// so they fail if your Open, ReadN or Teardown stops honouring the contract.
//
// The SDK runs your ReadN in a read-ahead goroutine and Teardown waits for it
// for up to 30 seconds. If ReadN is still running after that, Teardown returns
// sdk.source.reader_not_stopped and skips your Teardown, so whatever the
// connector holds leaks. Teardown cancels the Open context, which is the
// context ReadN receives, so a ReadN that honours its context returns at once.

// TestSource_Teardown_WhileReadIsBlocked tears down a source while the SDK's
// read-ahead goroutine is blocked inside the connector's ReadN. It fails when
// ReadN ignores its context, because Teardown then does not return.
func TestSource_Teardown_WhileReadIsBlocked(t *testing.T) {
	is := is.New(t)
	ctx := context.Background()

	s := openSource(t)
	// Open starts the read-ahead goroutine, which calls ReadN. Without this
	// check the test passes vacuously when the goroutine has not reached ReadN
	// or is parked somewhere else, e.g. on a full buffer, and Teardown stops
	// it without ReadN's context handling ever being exercised.
	waitForStack(t, "(*Source).ReadN")

	done := make(chan error, 1)
	go func() { done <- s.Teardown(ctx) }()
	select {
	case err := <-done:
		is.NoErr(err) // an error here is sdk.source.reader_not_stopped
	case <-time.After(5 * time.Second):
		t.Fatal("Teardown did not return while ReadN was blocked; does ReadN honour its context?")
	}
}

// TestSource_Open_AfterTeardown checks that a torn down source cannot be
// opened again.
func TestSource_Open_AfterTeardown(t *testing.T) {
	is := is.New(t)
	ctx := context.Background()

	s := newConfiguredSource(t)
	is.NoErr(s.Teardown(ctx))
	is.True(s.Open(ctx, nil) != nil) // Open after Teardown must fail
}

// TestSource_Teardown_AfterFailedOpenOrNoOpen checks that Teardown is safe
// when Open never ran, and when it is called twice.
func TestSource_Teardown_WithoutOpen(t *testing.T) {
	is := is.New(t)
	ctx := context.Background()

	s := connectorname.NewSource()
	is.NoErr(s.Teardown(ctx))
	is.NoErr(s.Teardown(ctx))
}

// newConfiguredSource returns a source behind the real middleware chain with
// batching on, so the SDK reads ahead in its own goroutine.
func newConfiguredSource(t *testing.T) sdk.Source {
	t.Helper()
	s := connectorname.NewSource()
	err := sdk.Util.ParseConfig(
		context.Background(),
		map[string]string{
			"global_config_param_name": "value",
			"sourceConfigParam":        "value",
			"sdk.batch.size":           "10",
			"sdk.batch.delay":          "100ms",
		},
		s.Config(),
		connectorname.Connector.NewSpecification().SourceParams,
	)
	if err != nil {
		t.Fatalf("parse config: %v", err)
	}
	return s
}

func openSource(t *testing.T) sdk.Source {
	t.Helper()
	s := newConfiguredSource(t)
	if err := s.Open(context.Background(), nil); err != nil {
		t.Fatalf("open: %v", err)
	}
	return s
}

// waitForStack fails the test unless fn shows up on some goroutine's stack
// within 5 seconds.
func waitForStack(t *testing.T, fn string) {
	t.Helper()
	buf := make([]byte, 1<<20)
	deadline := time.Now().Add(5 * time.Second)
	for {
		n := runtime.Stack(buf, true)
		if strings.Contains(string(buf[:n]), fn) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("no goroutine is blocked in %s; the test does not exercise it", fn)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
