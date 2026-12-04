package client

import (
	"errors"
	"strings"
	"testing"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

// Events written before a response, in the same write, reach Events in order
// and leave the response to the command.
func TestReadEventsBeforeResponse(t *testing.T) {
	srv, c := connect(t)

	got := sendAsync(t.Context(), c, protocol.CmdLook, "")
	srv.expect("LOOK")
	srv.send("EVT ROOM PRESENCE ENTER bob\n" +
		"EVT GLOBAL CHAT bob hello  everyone\n" +
		"EVT STATS players=3\n" +
		"OK look\n")

	wantOK(t, wait(t, got, "LOOK response"), "look")

	want := []protocol.Message{
		{Kind: protocol.KindEvent, Category: "ROOM", Type: "PRESENCE", Payload: "ENTER bob"},
		{Kind: protocol.KindEvent, Category: "GLOBAL", Type: "CHAT", Payload: "bob hello  everyone"},
		{Kind: protocol.KindEvent, Category: "STATS", Payload: "players=3"},
	}
	for i, w := range want {
		if ev := nextEvent(t, c); ev != w {
			t.Errorf("event %d = %+v, want %+v", i, ev, w)
		}
	}
}

// An invalid line must never shift the responses: an invalid response is
// still the response of the oldest command, while an invalid event and an
// empty line are dropped. Two commands are pending; the second one must
// always get "OK b".
func TestReadInvalidLines(t *testing.T) {
	long := strings.Repeat("x", protocol.MaxLineLen)
	tests := []struct {
		name    string
		lines   string
		wantErr error // error of the first command; nil means it gets "OK a"
	}{
		{"unknown response", "nonsense\nOK b\n", protocol.ErrUnknownMessage},
		{"lowercase ok", "ok a\nOK b\n", protocol.ErrUnknownMessage},
		{"malformed ERR", "ERR 42 OOPS\nOK b\n", protocol.ErrMalformedError},
		{"ERR without message", "ERR 404\nOK b\n", protocol.ErrMalformedError},
		{"response too long", "OK " + long + "\nOK b\n", protocol.ErrLineTooLong},
		{"control character", "OK a\x01\nOK b\n", protocol.ErrControlChar},
		{"invalid UTF-8", "OK \xff\nOK b\n", protocol.ErrInvalidUTF8},
		{"event without type", "EVT ROOM\nOK a\nOK b\n", nil},
		{"bare EVT", "EVT\nOK a\nOK b\n", nil},
		{"event too long", "EVT GLOBAL CHAT bob " + long + "\nOK a\nOK b\n", nil},
		{"empty line", "\nOK a\nOK b\n", nil},
		{"empty CRLF line", "\r\nOK a\r\nOK b\r\n", nil},
		{"empty lines between responses", "\n\nOK a\n\nOK b\n", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, c := connect(t)

			first := sendAsync(t.Context(), c, protocol.CmdLook, "")
			srv.expect("LOOK")
			second := sendAsync(t.Context(), c, protocol.CmdWho, "")
			srv.expect("WHO")
			srv.send(tt.lines)

			r := wait(t, first, "first response")
			if tt.wantErr == nil {
				wantOK(t, r, "a")
			} else if !errors.Is(r.err, tt.wantErr) {
				t.Errorf("first Send() error = %v, want %v", r.err, tt.wantErr)
			}
			wantOK(t, wait(t, second, "second response"), "b")
			// Events are handled before the responses that follow them.
			noEvent(t, c)
		})
	}
}

// TCP may split a line across several reads.
func TestReadSplitLine(t *testing.T) {
	srv, c := connect(t)

	got := sendAsync(t.Context(), c, protocol.CmdLook, "")
	srv.expect("LOOK")
	srv.send("OK caf\xc3") // split inside the UTF-8 encoding of "é"
	srv.send("\xa9 au")
	srv.send(" lait\r\n")
	wantOK(t, wait(t, got, "LOOK response"), "café au lait")
}

// A response with no pending command is dropped, and does not go to the
// next command.
func TestReadUnexpectedResponse(t *testing.T) {
	srv, c := connect(t)

	srv.send("OK stray\nEVT GLOBAL CHAT bob sync\n")
	// The event is read after the stray response: once it is received,
	// the stray response has been handled.
	nextEvent(t, c)

	got := sendAsync(t.Context(), c, protocol.CmdLook, "")
	srv.expect("LOOK")
	srv.send("OK look\n")
	wantOK(t, wait(t, got, "LOOK response"), "look")
}

// The server closes the connection while two commands wait for a response.
func TestReadServerClosed(t *testing.T) {
	srv, c := connect(t)

	first := sendAsync(t.Context(), c, protocol.CmdLook, "")
	srv.expect("LOOK")
	second := sendAsync(t.Context(), c, protocol.CmdWho, "")
	srv.expect("WHO")
	_ = srv.conn.Close()

	for _, ch := range []<-chan reply{first, second} {
		r := wait(t, ch, "pending command error")
		if !errors.Is(r.err, ErrClosed) || !errors.Is(r.err, ErrServerClosed) {
			t.Errorf("Send() error = %v, want %v and %v", r.err, ErrClosed, ErrServerClosed)
		}
	}
	wantEnded(t, c, ErrServerClosed)

	if _, err := c.Send(t.Context(), protocol.CmdLook, ""); !errors.Is(err, ErrClosed) {
		t.Errorf("Send() after server close error = %v, want %v", err, ErrClosed)
	}
}

// Events still buffered when the server closes are delivered before Events
// is closed.
func TestReadEventsBeforeClose(t *testing.T) {
	srv, c := connect(t)

	srv.send("EVT GLOBAL CHAT bob bye\n")
	_ = srv.conn.Close()

	wait(t, c.Done(), "Done()")
	ev, ok := <-c.Events()
	if !ok || ev.Payload != "bob bye" {
		t.Errorf("event = %+v, %v; want the CHAT event", ev, ok)
	}
	if _, ok := <-c.Events(); ok {
		t.Error("Events() still open after the last event")
	}
}
