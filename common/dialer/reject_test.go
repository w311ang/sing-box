package dialer

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"slices"
	"testing"
	"time"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/common/iponly"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing/common/buf"
	"github.com/sagernet/sing/common/bufio"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
	"github.com/sagernet/sing/service"
)

func TestDestinationReject(t *testing.T) {
	for _, o := range []*option.DirectRejectOptions{nil, {}} {
		if p, err := NewDestinationReject(o); p != nil || err != nil {
			t.Fatal(p, err)
		}
	}
	if _, err := NewDestinationReject(&option.DirectRejectOptions{IPCIDR: []string{"invalid"}}); err == nil {
		t.Fatal("invalid CIDR accepted")
	}
	p, err := NewDestinationReject(&option.DirectRejectOptions{IPIsPrivate: true, IPCIDR: []string{"100.64.0.0/10", "2001:db8::/32", "::ffff:192.0.2.0/120", "203.0.113.7"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"127.0.0.1", "::1", "10.2.3.4", "::ffff:127.0.0.1", "fc00::1", "fe80::1%eth0", "224.0.0.1", "0.0.0.0", "::", "100.127.255.255", "2001:db8::2", "192.0.2.4", "203.0.113.7"} {
		if !p.Blocked(netip.MustParseAddr(s)) {
			t.Error(s)
		}
	}
	for _, s := range []string{"8.8.8.8", "2606:4700:4700::1111", "100.128.0.1"} {
		if p.Blocked(netip.MustParseAddr(s)) {
			t.Error(s)
		}
	}
}

type rejectTestDNS struct {
	adapter.DNSRouter
	answers []netip.Addr
	calls   int
}

func (r *rejectTestDNS) Lookup(context.Context, string, adapter.DNSQueryOptions) ([]netip.Addr, error) {
	r.calls++
	return r.answers, nil
}

func TestRejectAfterLookup(t *testing.T) {
	p, err := NewDestinationReject(&option.DirectRejectOptions{IPIsPrivate: true})
	if err != nil {
		t.Fatal(err)
	}
	local := netip.MustParseAddr("127.0.0.1")
	public := netip.MustParseAddr("8.8.8.8")
	r := &rejectTestDNS{answers: []netip.Addr{local, public, local}}
	ctx := service.ContextWith[adapter.DNSRouter](context.Background(), r)
	guard := &DefaultDialer{reject: p}
	d := NewResolveDialer(ctx, guard, true, "", adapter.DNSQueryOptions{}, 0)
	dst := M.Socksaddr{Fqdn: "test.invalid", Port: 80}
	c, chosen, err := guard.ListenSerialNetworkPacket(ctx, dst, r.answers, nil)
	if err != nil {
		t.Fatal(err)
	}
	c.Close()
	if chosen != public || r.answers[0] != local {
		t.Fatal(chosen, r.answers)
	}
	r.answers = []netip.Addr{local}
	if _, err = d.DialContext(ctx, "tcp", dst); !errors.Is(err, ErrDestinationRejected) || r.calls != 1 {
		t.Fatal(err, r.calls)
	}
	bound := &interfaceDialer{parent: guard}
	if _, err = bound.DialContext(ctx, "tcp", M.SocksaddrFrom(local, 80)); !errors.Is(err, ErrDestinationRejected) {
		t.Fatal(err)
	}
	if _, err = d.ListenPacket(ctx, dst); err == nil {
		t.Fatal("UDP allowed")
	}
	if _, _, err = guard.ListenSerialNetworkPacket(ctx, dst, r.answers, nil); err == nil {
		t.Fatal("serial UDP allowed")
	}
	if _, err = guard.DialContext(ctx, "udp", M.SocksaddrFrom(local, 53)); err == nil {
		t.Fatal("connected UDP allowed")
	}
	if _, err = guard.DialContext(ctx, "tcp", M.SocksaddrFrom(local, 80)); err == nil {
		t.Fatal("TCP allowed")
	}
}

func guardedTestConn(c net.PacketConn, p *DestinationReject) *iponly.PacketConn {
	conn := iponly.NewPacketConn(nil, c)
	conn.CheckDestination = p.Check
	return conn
}

func TestRejectPacketWrite(t *testing.T) {
	p, err := NewDestinationReject(&option.DirectRejectOptions{IPCIDR: []string{"127.0.0.0/8"}})
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	c := guardedTestConn(listener, p)
	if n, err := c.WriteTo([]byte("test"), listener.LocalAddr()); n != 0 || err == nil {
		t.Fatal(n, err)
	}
}

func TestRejectPacketBatch(t *testing.T) {
	c, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	p, err := NewDestinationReject(&option.DirectRejectOptions{IPCIDR: []string{"127.0.0.2/32"}})
	if err != nil {
		t.Fatal(err)
	}
	raw := bufio.NewPacketConn(c)
	guarded := guardedTestConn(c, p)
	_, beforeRead := bufio.CreatePacketBatchReadWaiter(raw)
	_, afterRead := bufio.CreatePacketBatchReadWaiter(guarded)
	_, beforeWrite := bufio.CreatePacketBatchWriter(raw)
	writer, afterWrite := bufio.CreatePacketBatchWriter(guarded)
	t.Logf("batch read %v -> %v, write %v -> %v", beforeRead, afterRead, beforeWrite, afterWrite)
	if beforeRead != afterRead || beforeWrite != afterWrite {
		t.Fatal("batch capability changed")
	}
	dst := M.SocksaddrFromNet(c.LocalAddr()).Unwrap()
	blocked := M.SocksaddrFrom(netip.MustParseAddr("127.0.0.2"), dst.Port)
	if err := guarded.WritePacket(buf.As([]byte("blocked")), blocked); err == nil {
		t.Fatal("WritePacket allowed blocked IP")
	}
	if !afterWrite {
		t.Skip("no native packet batch support")
	}
	if err := writer.WritePacketBatch([]*buf.Buffer{buf.As([]byte("invalid"))}, nil); err == nil {
		t.Fatal("invalid lengths accepted")
	}
	if err := writer.WritePacketBatch([]*buf.Buffer{buf.As([]byte("drop"))}, []M.Socksaddr{blocked}); err != nil {
		t.Fatal(err)
	}
	if err := writer.WritePacketBatch([]*buf.Buffer{buf.As([]byte("one")), buf.As([]byte("drop")), buf.As([]byte("two"))}, []M.Socksaddr{dst, blocked, dst}); err != nil {
		t.Fatal(err)
	}
	if err := c.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"one", "two"} {
		var b [32]byte
		n, _, err := c.ReadFrom(b[:])
		if err != nil || string(b[:n]) != want {
			t.Fatalf("want %s, got %q: %v", want, b[:n], err)
		}
	}
}

type recordingBatch struct {
	N.NetPacketConn
	calls     int
	addresses []M.Socksaddr
}

func (r *recordingBatch) WritePacketBatch(buffers []*buf.Buffer, destinations []M.Socksaddr) error {
	defer buf.ReleaseMulti(buffers)
	r.calls++
	r.addresses = append(r.addresses, destinations...)
	return nil
}

func TestRejectMixedBatch(t *testing.T) {
	p, err := NewDestinationReject(&option.DirectRejectOptions{IPIsPrivate: true})
	if err != nil {
		t.Fatal(err)
	}
	recorder := new(recordingBatch)
	w, ok := guardedTestConn(recorder, p).CreatePacketBatchWriter()
	if !ok {
		t.Fatal("missing batch writer")
	}
	local := M.SocksaddrFrom(netip.IPv6Loopback(), 53)
	remote := M.SocksaddrFrom(netip.MustParseAddr("8.8.8.8"), 53)
	for _, targets := range [][]M.Socksaddr{{local, local}, {local, remote, local, remote}} {
		buffers := make([]*buf.Buffer, len(targets))
		for i := range targets {
			buffers[i] = buf.New()
		}
		if err := w.WritePacketBatch(buffers, targets); err != nil {
			t.Fatal(err)
		}
	}
	if recorder.calls != 1 || !slices.Equal(recorder.addresses, []M.Socksaddr{remote, remote}) {
		t.Fatal(recorder)
	}
}
