package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

// A loopback MySQL fixture accepts one login and only COM_PING, never SQL.
func mysqlFixture(conn net.Conn, deny bool) error {
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(3 * time.Second))
	send := func(seq byte, data string) error {
		_, err := conn.Write(append([]byte{byte(len(data)), 0, 0, seq}, data...))
		return err
	}
	recv := func() ([]byte, error) {
		var header [4]byte
		if _, err := io.ReadFull(conn, header[:]); err != nil {
			return nil, err
		}
		b := make([]byte, int(header[0])+256*int(header[1]))
		_, err := io.ReadFull(conn, b)
		return b, err
	}
	if err := send(0, "\x0a8.0.30\x00\x01\x00\x00\x00abcdefgh\x00\xff\xf7\x21\x02\x00\x08\x00\x15"+strings.Repeat("\x00", 10)+"abcdefghijkl\x00mysql_native_password\x00"); err != nil {
		return err
	}
	if _, err := recv(); err != nil {
		return err
	}
	if deny {
		return send(2, "\xff\x15\x04#28000Access denied (private-detail)")
	}
	const ok = "\x00\x00\x00\x02\x00\x00\x00"
	if err := send(2, ok); err != nil {
		return err
	}
	cmd, err := recv()
	if err != nil {
		return err
	}
	if string(cmd) != "\x0e" {
		return fmt.Errorf("expected COM_PING, received %x", cmd)
	}
	if err := send(1, ok); err != nil {
		return err
	}
	cmd, err = recv()
	if err != nil {
		return err
	}
	if string(cmd) != "\x01" {
		return fmt.Errorf("expected COM_QUIT, received %x", cmd)
	}
	return nil
}

func TestLoginOnly(t *testing.T) {
	for _, mode := range []string{"success", "denied", "cancel", "timeout"} {
		t.Run(mode, func(t *testing.T) {
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer ln.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			done := make(chan error, 1)
			go func() {
				conn, err := ln.Accept()
				if err == nil {
					if mode == "timeout" {
						defer conn.Close()
						<-ctx.Done()
					} else if mode == "cancel" {
						cancel()
						defer conn.Close()
					} else {
						err = mysqlFixture(conn, mode == "denied")
					}
				}
				done <- err
			}()
			s := Settings{draftDSN: "my://tester:sample@" + ln.Addr().String() + "/demo?hide_auto_increment=true"}
			err = generate(ctx, "", s, true, nil)
			ln.Close()
			if serverErr := <-done; serverErr != nil {
				t.Fatal(serverErr)
			}
			switch mode {
			case "timeout":
				if err == nil || !strings.Contains(err.Error(), "超时") {
					t.Fatal(err)
				}
			case "success":
				if err != nil {
					t.Fatal(err)
				}
			case "denied":
				if err == nil || !strings.Contains(err.Error(), "登录失败") || strings.Contains(err.Error(), "private-detail") {
					t.Fatal(err)
				}
			case "cancel":
				if err == nil || !strings.Contains(err.Error(), "取消") {
					t.Fatal(err)
				}
			}
		})
	}
}
