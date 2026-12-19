package adapters

import (
	"context"
	"io"
	"testing"
	"time"
)

type blockingRunner struct {
	started chan struct{}
}

func (b *blockingRunner) Execute(ctx context.Context, _ string, _ string, _ io.Reader, _ io.Writer, _ io.Writer) error {
	close(b.started)
	<-ctx.Done()
	return ctx.Err()
}

func TestExecutorAdapterCancelUnblocksPipeAndEmit(t *testing.T) {
	started := make(chan struct{})
	ea := NewExecutorAdapter(&blockingRunner{started: started})
	h, err := ea.Run(context.Background(), "block", []string{"sleep 60"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	<-started
	h.Cancel()
	select {
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for cancelled stream to close")
	case <-func() chan struct{} {
		done := make(chan struct{})
		go func() {
			for range h.Events() {
			}
			close(done)
		}()
		return done
	}():
	}

	// Deterministically cover pre-cancelled ctx in streamOutput
	cctx2, cancel2 := context.WithCancel(context.Background())
	cancel2()
	r2, w2 := io.Pipe()
	_ = w2.Close()
	streamOutput(cctx2, r2, make(chan RunEvent, 1))

	// Also cover cancelled sendEvent inside emitChunkLines
	cctx, cancel := context.WithCancel(context.Background())
	cancel()
	ch := make(chan RunEvent)
	if tail := emitChunkLines(cctx, "line1\nline2\n", ch); tail != "" {
		t.Fatalf("expected empty tail on cancelled emit, got %q", tail)
	}
}
