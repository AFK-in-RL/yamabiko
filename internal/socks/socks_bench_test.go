// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package socks

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/netip"
	"testing"
)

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
		splice(clientRW{bufio.NewReader(a1), a1}, b1)
	}
}

type benchUDPEchoDialer struct {
	echoAddr string
}

func (d benchUDPEchoDialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	return (&net.Dialer{}).DialContext(ctx, "udp", d.echoAddr)
}

func BenchmarkUDPAssociateRelay(b *testing.B) {
	// Loopback UDP echo target.
	echo, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		b.Fatal(err)
	}
	defer echo.Close()
	go func() {
		buf := make([]byte, 2048)
		for {
			n, from, err := echo.ReadFromUDP(buf)
			if err != nil {
				return
			}
			_, _ = echo.WriteToUDP(buf[:n], from)
		}
	}()

	pc, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		b.Fatal(err)
	}
	defer pc.Close()

	cli, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		b.Fatal(err)
	}
	defer cli.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	srv := &Server{dialer: benchUDPEchoDialer{echoAddr: echo.LocalAddr().String()}, dialTO: handshakeTimeout}
	a := &association{
		s:       srv,
		pc:      pc,
		peer:    netip.MustParseAddr("127.0.0.1"),
		targets: map[string]*udpTarget{},
	}
	go a.run(ctx)

	ea := echo.LocalAddr().(*net.UDPAddr)
	pkt := appendSocksAddr([]byte{0, 0, 0}, "127.0.0.1", ea.Port)
	pkt = append(pkt, make([]byte, 1200)...)
	reply := make([]byte, 2048)

	// Warm up target goroutine.
	if _, err := cli.WriteToUDP(pkt, pc.LocalAddr().(*net.UDPAddr)); err != nil {
		b.Fatal(err)
	}
	if _, _, err := cli.ReadFromUDP(reply); err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	for b.Loop() {
		if _, err := cli.WriteToUDP(pkt, pc.LocalAddr().(*net.UDPAddr)); err != nil {
			b.Fatal(err)
		}
		if _, _, err := cli.ReadFromUDP(reply); err != nil {
			b.Fatal(err)
		}
	}
	cancel()
	_ = pc.Close()
	a.closeAll()
}
