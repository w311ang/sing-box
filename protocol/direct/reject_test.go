package direct

import (
	"context"
	"net/netip"
	"testing"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	N "github.com/sagernet/sing/common/network"
	"github.com/sagernet/sing/service"
)

type testTransports struct{ adapter.DNSTransportManager }

func (testTransports) Transport(string) (adapter.DNSTransport, bool) { return nil, true }

func TestDirectRejectPreMatch(t *testing.T) {
	ctx := service.ContextWith[adapter.DNSTransportManager](context.Background(), testTransports{})
	for _, enabled := range []bool{false, true} {
		var opts option.DirectOutboundOptions
		opts.DomainResolver = &option.DomainResolveOptions{Server: "test"}
		if enabled {
			opts.Reject = &option.DirectRejectOptions{IPIsPrivate: true}
		}
		out, err := NewOutbound(ctx, nil, log.NewNOPFactory().NewLogger("direct"), "direct", opts)
		if err != nil {
			t.Fatal(err)
		}
		h := out.(*Outbound)
		if h.icmpPort == nil {
			t.Fatal("missing ICMP port")
		}
		t.Cleanup(func() { h.icmpPort.Close() })
		for _, network := range []string{N.NetworkTCP, N.NetworkUDP, N.NetworkICMP} {
			for _, ip := range []netip.Addr{{}, netip.MustParseAddr("8.8.8.8"), netip.IPv6Loopback()} {
				want := adapter.PreMatchContinue
				if network == N.NetworkICMP {
					want = adapter.PreMatchFlow
					if enabled && ip.IsLoopback() {
						want = adapter.PreMatchReject
					}
				}
				if got := h.PreMatchFlow(network, ip); got != want {
					t.Errorf("enabled=%v %s %v: got %v want %v", enabled, network, ip, got, want)
				}
			}
		}
	}
}
