package client

import (
	"errors"
	"testing"

	"github.com/samarkarian/TheAnswerProtocol/internal/protocol"
)

func TestQuit(t *testing.T) {
	tests := []struct {
		name        string
		serverClose bool // the server closes the connection after "OK bye"
	}{
		{"server closes", true},
		{"server stays open", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, c := connect(t)

			done := make(chan error, 1)
			go func() { done <- c.Quit(t.Context()) }()
			srv.expect("QUIT")
			srv.send("OK bye\n")
			if tt.serverClose {
				_ = srv.conn.Close()
			}

			if err := wait(t, done, "Quit()"); err != nil {
				t.Fatalf("Quit() error = %v", err)
			}
			wantEnded(t, c, nil)
		})
	}
}

// A refused QUIT leaves the client usable, and a later end of the
// connection is reported as an error again.
func TestQuitRefused(t *testing.T) {
	srv, c := connect(t)

	done := make(chan error, 1)
	go func() { done <- c.Quit(t.Context()) }()
	srv.expect("QUIT")
	srv.send("ERR 400 BAD_REQUEST\n")

	var serverErr *ServerError
	if err := wait(t, done, "Quit()"); !errors.As(err, &serverErr) {
		t.Fatalf("Quit() error = %v, want a *ServerError", err)
	}

	got := sendAsync(t.Context(), c, protocol.CmdWho, "")
	srv.expect("WHO")
	srv.send("OK players=1\n")
	wantOK(t, wait(t, got, "WHO response"), "players=1")

	_ = srv.conn.Close()
	wantEnded(t, c, ErrServerClosed)
}
