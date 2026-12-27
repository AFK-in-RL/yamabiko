// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package names

import (
	"context"
	"net/netip"
	"sync/atomic"
	"testing"
	"time"
)

type testTunnelDNS struct{ calls atomic.Int32 }

func (r *testTunnelDNS) Exchange(_ context.Context, msg []byte) ([]byte, error) {
	r.calls.Add(1)
	return makeAnswer(msg, 300, "203.0.113.9"), nil
}

func TestTunnelDoH(t *testing.T) {
	src := netip.MustParseAddrPort("192.0.2.2:50000")
	dst := netip.MustParseAddrPort("192.0.2.53:53")
	other := netip.MustParseAddrPort("192.0.2.54:53")
	rules := NewRules("east")
	for _, line := range []string{"domain,lane.example,east", "domain,proxy.example,proxy"} {
		if err := rules.Add(line, ""); err != nil {
			t.Fatal(err)
		}
	}
	direct, _ := NewSet(nil)
	out := make(chan []byte, 8)
	r := new(testTunnelDNS)
	opt := Options{Tunnel: r, Rules: rules, Direct: direct, Auto: true, Subnet: netip.MustParsePrefix("192.0.2.0/24"), ServeStale: time.Hour,
		ToApp: func(p []byte) error { out <- p; return nil }}
	opt.TunnelDoH = []netip.Addr{dst.Addr()}
	d := New(opt)
	go d.Run(t.Context())
	send := func(name string, id uint16, to netip.AddrPort) bool {
		pkt, _ := buildUDP(src, to, query(t, id, name, typeA))
		return d.RouteOutbound(pkt)
	}
	if !send("lane.example", 1, dst) || !send("proxy.example", 2, other) {
		t.Fatal("redirected lane or unrelated resolver")
	}
	for _, name := range []string{"proxy.example", "new.example"} {
		for id := uint16(3); id <= 4; id++ {
			before := r.calls.Load()
			if send(name, id, dst) {
				t.Fatalf("%s: still needs a raw UDP reply", name)
			}
			select {
			case pkt := <-out:
				u, ok := parseUDP(pkt)
				got, q, code, _, a, valid := parseResponse(u.Payload)
				if !ok || !valid || u.Src != dst || u.Dst != src || got != id || q.Name != name || code != 0 || len(a) != 1 {
					t.Fatalf("bad reply for %s: id=%d code=%d", name, got, code)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("no DNS reply")
			}
			if id == 4 && r.calls.Load() != before {
				t.Fatal("fresh cache hit queried upstream")
			}
		}
	}
}
