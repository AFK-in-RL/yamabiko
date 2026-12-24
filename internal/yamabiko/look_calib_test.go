// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package yamabiko

import (
	"testing"

	"github.com/AFK-in-RL/tsubasa/relay"
	"github.com/AFK-in-RL/tsubasa/subscribe"
)

// TestShapeNodeDisablesCalibrateUnderLook verifies that nodes configured with a
// QUIC/TLS disguise disable the t=0 calibration probe burst.
func TestShapeNodeDisablesCalibrateUnderLook(t *testing.T) {
	base := relay.Config{Calibrate: true}
	n := subscribe.Node{
		Name:      "quic-exit",
		Server:    "198.51.100.1:15300",
		Transport: "udp",
		Look:      "quic",
		SNI:       "www.example.org",
	}
	nb := shapeNode(base, n, make([]byte, 32))
	if nb.Cfg.Calibrate {
		t.Fatal("expected Calibrate=false under look=quic")
	}
	plain := subscribe.Node{
		Name:      "plain-exit",
		Server:    "198.51.100.1:15300",
		Transport: "udp",
	}
	nb2 := shapeNode(base, plain, make([]byte, 32))
	if !nb2.Cfg.Calibrate {
		t.Fatal("expected Calibrate=true preserved for plain node without look")
	}
}
