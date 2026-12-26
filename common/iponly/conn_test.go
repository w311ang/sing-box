package iponly

import (
	"net/netip"
	"os"
	"slices"
	"testing"

	"github.com/sagernet/sing/common/buf"
	M "github.com/sagernet/sing/common/metadata"
)

type batchRecorder struct{ ports []uint16 }

func (r *batchRecorder) WritePacketBatch(buffers []*buf.Buffer, destinations []M.Socksaddr) error {
	defer buf.ReleaseMulti(buffers)
	for _, dst := range destinations {
		r.ports = append(r.ports, dst.Port)
	}
	return nil
}

func TestBatchDestinationChecks(t *testing.T) {
	a := netip.MustParseAddr("192.0.2.1")
	b := netip.IPv6Loopback()
	var checks []netip.Addr
	recorder := new(batchRecorder)
	w := packetBatchWriter{PacketConn: &PacketConn{CheckDestination: func(ip netip.Addr) error {
		checks = append(checks, ip)
		if ip == b {
			return os.ErrPermission
		}
		return nil
	}}, writer: recorder}
	for range 2 {
		var buffers []*buf.Buffer
		var destinations []M.Socksaddr
		for i, ip := range []netip.Addr{a, a, b, b, a} {
			buffers = append(buffers, buf.New())
			destinations = append(destinations, M.SocksaddrFrom(ip, uint16(100+i)))
		}
		if err := w.WritePacketBatch(buffers, destinations); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(checks, []netip.Addr{a, b, a, a, b, a}) {
		t.Fatalf("checked %v", checks)
	}
	if !slices.Equal(recorder.ports, []uint16{100, 101, 104, 100, 101, 104}) {
		t.Fatalf("forwarded %v", recorder.ports)
	}
}
