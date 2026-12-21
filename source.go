package connectorname

import (
	"context"

	"github.com/conduitio/conduit-commons/opencdc"
	sdk "github.com/conduitio/conduit-connector-sdk"
)

type Source struct {
	sdk.UnimplementedSource

	config           SourceConfig
	lastPositionRead opencdc.Position //nolint:unused // this is just an example
}

type SourceConfig struct {
	sdk.DefaultSourceMiddleware
	// Config includes parameters that are the same in the source and destination.
	Config
	// SourceConfigParam must be provided by the user.
	SourceConfigParam string `json:"sourceConfigParam" validate:"required"`
}

func (s *SourceConfig) Validate(context.Context) error {
	// Custom validation or parsing should be implemented here.
	return nil
}

func NewSource() sdk.Source {
	// Create Source and wrap it in the default middleware.
	return sdk.SourceWithMiddleware(&Source{})
}

func (s *Source) Config() sdk.SourceConfig {
	return &s.config
}

func (s *Source) Open(ctx context.Context, _ opencdc.Position) error {
	// Open is called after Configure to signal the plugin it can prepare to
	// start producing records. If needed, the plugin should open connections in
	// this function. The position parameter will contain the position of the
	// last record that was successfully processed, Source should therefore
	// start producing records after this position.
	//
	// The context passed to Open is not only for Open. The SDK keeps it alive
	// after Open returns and cancels it in Teardown (and when Conduit sends a
	// stop signal), so it is the right parent for a long-lived goroutine that
	// should stop with the source. Anything derived from it is cancelled before
	// your Teardown runs, so do not rely on it for a final flush or commit in
	// Teardown; use the Teardown context or a context you own for that.
	//
	// Teardown can run without Open (for example when Conduit only validates a
	// configuration), and Open fails if Teardown ran first. Do not assume
	// anything created here exists in Teardown.
	_ = ctx // use ctx for blocking calls made here, e.g. dialing the source.
	return nil
}

func (s *Source) ReadN(ctx context.Context, _ int) ([]opencdc.Record, error) {
	// ReadN is the same as Read, but returns a batch of records. The connector
	// is expected to return at most n records. If there are fewer records
	// available, it should return all of them. If there are no records available
	// it should block until there are records available or the context is
	// cancelled. If the context is cancelled while ReadN is running, it should
	// return the context error.
	//
	// Every blocking call in ReadN must stop when ctx is cancelled. Teardown
	// waits for ReadN to return for up to 30 seconds, and if it has not
	// returned by then it fails with the error code
	// sdk.source.reader_not_stopped and does NOT call your Teardown, so
	// whatever your connector holds (connections, files, goroutines) leaks.
	// Pass ctx to the client library, or select on ctx.Done() next to the
	// blocking operation.
	//
	// This stub has no records to produce, so it blocks until ctx is done.
	// Replace the select with a read from the source system. Do not return an
	// empty batch immediately: the SDK would call ReadN again in a busy loop.
	<-ctx.Done()
	return nil, ctx.Err()
}

func (s *Source) Ack(_ context.Context, _ opencdc.Position) error {
	// Ack signals to the implementation that the record with the supplied
	// position was successfully processed. This method might be called after
	// the context of Read is already cancelled, since there might be
	// outstanding acks that need to be delivered. When Teardown is called it is
	// guaranteed there won't be any more calls to Ack.
	// Ack can be called concurrently with Read.
	return nil
}

func (s *Source) Teardown(_ context.Context) error {
	// Teardown signals to the plugin that there will be no more calls to any
	// other function. After Teardown returns, the plugin should be ready for a
	// graceful shutdown. The SDK has already cancelled the Open context and
	// waited for ReadN to return, so ReadN is not running here.
	//
	// Teardown must be safe when Open never ran or failed: check that a field
	// is set before closing it. It must also be safe to call more than once.
	return nil
}
