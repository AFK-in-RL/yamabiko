// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package netstack

import (
	"io"
	"net"
	"testing"
	"time"
)

type benchUDPConn struct {
	payload   []byte
	remaining int
	deadlines int
}

func (c *benchUDPConn) Read(p []byte) (int, error) {
	if c.remaining <= 0 {
		return 0, io.EOF
	}
	c.remaining--
	return copy(p, c.payload), nil
}
func (c *benchUDPConn) Write(p []byte) (int, error)        { return len(p), nil }
func (c *benchUDPConn) Close() error                       { return nil }
func (c *benchUDPConn) LocalAddr() net.Addr                { return nil }
func (c *benchUDPConn) RemoteAddr() net.Addr               { return nil }
func (c *benchUDPConn) SetDeadline(time.Time) error        { return nil }
func (c *benchUDPConn) SetReadDeadline(time.Time) error    { c.deadlines++; return nil }
func (c *benchUDPConn) SetWriteDeadline(time.Time) error   { return nil }

func BenchmarkCopyIdleUDP(b *testing.B) {
	src := &benchUDPConn{payload: make([]byte, 1200)}
	dst := &benchUDPConn{}
	b.ReportAllocs()
	for b.Loop() {
		src.remaining = 256
		copyIdle(dst, src, udpRelayIdle)
	}
}

func BenchmarkSpliceTCP(b *testing.B) {
	payload := make([]byte, 64<<10)
	b.ReportAllocs()
	for b.Loop() {
		a1, a2 := net.Pipe()
		b1, b2 := net.Pipe()
		go func() {
			_, _ = a2.Write(payload)
			_ = a2.Close()
		}()
		go func() {
			_, _ = io.Copy(io.Discard, b2)
			_ = b2.Close()
		}()
		splice(a1, b1, 0)
	}
}
