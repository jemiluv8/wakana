//go:build e2e

package e2e

import (
	"io"
	"net"
	"net/textproto"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const rejectedMailRecipient = "undeliverable@example.test"

type capturedMail struct {
	recipient string
	data      string
}

func startSMTPCapture(t *testing.T) (*net.TCPAddr, <-chan capturedMail) {
	t.Helper()
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	require.NoError(t, err)

	inbox := make(chan capturedMail, 8)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			captureSMTPMessage(conn, inbox)
		}
	}()

	t.Cleanup(func() {
		require.NoError(t, listener.Close())
		<-done
	})
	return listener.Addr().(*net.TCPAddr), inbox
}

// The capture server implements the single-message SMTP exchange used by the API.
func captureSMTPMessage(conn net.Conn, inbox chan<- capturedMail) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
	smtp := textproto.NewConn(conn)
	if err := smtp.PrintfLine("220 localhost"); err != nil {
		return
	}

	var message capturedMail
	for {
		line, err := smtp.ReadLine()
		if err != nil {
			return
		}

		command, argument, _ := strings.Cut(line, " ")
		reply := "250 OK"
		switch strings.ToUpper(command) {
		case "EHLO", "HELO", "MAIL":
		case "RCPT":
			recipient := strings.Trim(strings.TrimPrefix(argument, "TO:"), "<>")
			if recipient == rejectedMailRecipient {
				reply = "550 Recipient rejected by e2e SMTP server"
			} else {
				message.recipient = recipient
			}
		case "DATA":
			if err := smtp.PrintfLine("354 End data with <CRLF>.<CRLF>"); err != nil {
				return
			}
			data, err := io.ReadAll(smtp.DotReader())
			if err != nil {
				return
			}
			message.data = string(data)
			select {
			case inbox <- message:
			default:
				reply = "451 Capture inbox full"
			}
		case "QUIT":
			_ = smtp.PrintfLine("221 Bye")
			return
		default:
			reply = "502 Command not implemented"
		}
		if err := smtp.PrintfLine("%s", reply); err != nil {
			return
		}
	}
}
