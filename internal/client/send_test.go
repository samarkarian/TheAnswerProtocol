package client

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

func TestSend(t *testing.T) {
	srv, c := connect(t)

	got := sendAsync(t.Context(), c, protocol.CmdLook, "")
	srv.expect("LOOK")
	srv.send("OK look data\n")
	wantOK(t, wait(t, got, "LOOK response"), "look data")
}

func TestSendServerError(t *testing.T) {
	srv, c := connect(t)

	got := sendAsync(t.Context(), c, protocol.CmdTake, "herbs")
	srv.expect("TAKE herbs")
	srv.send("ERR 404 ITEM_NOT_FOUND\n")

	r := wait(t, got, "TAKE response")
	var serverErr *ServerError
	if !errors.As(r.err, &serverErr) {
		t.Fatalf("Send() error = %v, want a *ServerError", r.err)
	}
	if serverErr.Code != 404 || serverErr.Message != "ITEM_NOT_FOUND" {
		t.Errorf("ServerError = %+v, want 404 ITEM_NOT_FOUND", serverErr)
	}
	if r.msg != (protocol.Message{}) {
		t.Errorf("Send() message = %+v, want zero value on error", r.msg)
	}
}

// An invalid command name is refused before anything is written,
// so it takes no place in the queue of pending commands.
func TestSendInvalidCommand(t *testing.T) {
	srv, c := connect(t)

	if _, err := c.Send(t.Context(), "LO OK", ""); !errors.Is(err, protocol.ErrInvalidCommand) {
		t.Fatalf("Send() error = %v, want %v", err, protocol.ErrInvalidCommand)
	}

	got := sendAsync(t.Context(), c, protocol.CmdWho, "")
	srv.expect("WHO")
	srv.send("OK players=1\n")
	wantOK(t, wait(t, got, "WHO response"), "players=1")
}

// Two goroutines send at the same time: each must receive the response
// to its own command, whatever order the commands were written in.
func TestSendConcurrent(t *testing.T) {
	srv, c := connect(t)

	look := sendAsync(t.Context(), c, protocol.CmdLook, "")
	who := sendAsync(t.Context(), c, protocol.CmdWho, "")
	first, second := srv.readLine(), srv.readLine()
	srv.send("OK for=" + first + "\nOK for=" + second + "\n")

	wantOK(t, wait(t, look, "LOOK response"), "for=LOOK")
	wantOK(t, wait(t, who, "WHO response"), "for=WHO")
}

// A command whose context ends keeps its place in the queue: its late
// response must be dropped, not given to the next command.
func TestSendContextDone(t *testing.T) {
	srv, c := connect(t)

	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	late := sendAsync(ctx, c, protocol.CmdLook, "")
	srv.expect("LOOK")
	if r := wait(t, late, "LOOK error"); !errors.Is(r.err, context.DeadlineExceeded) {
		t.Fatalf("Send() error = %v, want %v", r.err, context.DeadlineExceeded)
	}

	next := sendAsync(t.Context(), c, protocol.CmdWho, "")
	srv.expect("WHO")
	srv.send("OK for=LOOK\nOK for=WHO\n")
	wantOK(t, wait(t, next, "WHO response"), "for=WHO")
}

func TestSendContextAlreadyDone(t *testing.T) {
	srv, c := connect(t)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := c.Send(ctx, protocol.CmdLook, ""); !errors.Is(err, context.Canceled) {
		t.Fatalf("Send() error = %v, want %v", err, context.Canceled)
	}

	// Nothing was written: the next command is the first one the server reads.
	got := sendAsync(t.Context(), c, protocol.CmdWho, "")
	srv.expect("WHO")
	srv.send("OK players=1\n")
	wantOK(t, wait(t, got, "WHO response"), "players=1")
}

func TestSendAfterClose(t *testing.T) {
	_, c := connect(t)
	_ = c.Close()
	wait(t, c.Done(), "Done()")

	// The server does not read: Send must fail without writing.
	got := sendAsync(t.Context(), c, protocol.CmdLook, "")
	if r := wait(t, got, "LOOK error"); !errors.Is(r.err, ErrClosed) {
		t.Fatalf("Send() error = %v, want %v", r.err, ErrClosed)
	}
}
