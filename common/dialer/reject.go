package dialer

import (
	"errors"
	"fmt"
	"net/netip"

	"github.com/sagernet/sing-box/option"
	N "github.com/sagernet/sing/common/network"

	"go4.org/netipx"
)

var ErrDestinationRejected = errors.New("direct: rejected destination")

type DestinationReject struct {
	private bool
	ips     *netipx.IPSet
}

func NewDestinationReject(o *option.DirectRejectOptions) (*DestinationReject, error) {
	if o == nil || (!o.IPIsPrivate && len(o.IPCIDR) == 0) {
		return nil, nil
	}
	var b netipx.IPSetBuilder
	for i, s := range o.IPCIDR {
		if a, err := netip.ParseAddr(s); err == nil && a.Zone() == "" {
			b.Add(a.Unmap())
			continue
		}
		p, err := netip.ParsePrefix(s)
		if err != nil {
			return nil, fmt.Errorf("reject.ip_cidr[%d]: %w", i, err)
		}
		if p.Addr().Is4In6() && p.Bits() >= 96 {
			p = netip.PrefixFrom(p.Addr().Unmap(), p.Bits()-96)
		}
		b.AddPrefix(p)
	}
	ips, err := b.IPSet()
	if err != nil {
		return nil, err
	}
	return &DestinationReject{o.IPIsPrivate, ips}, nil
}

func (r *DestinationReject) Blocked(ip netip.Addr) bool {
	ip = ip.WithZone("").Unmap()
	return !ip.IsValid() || (r.private && !N.IsPublicAddr(ip)) || r.ips.Contains(ip)
}

func (r *DestinationReject) Check(ip netip.Addr) error {
	if r != nil && r.Blocked(ip) {
		return fmt.Errorf("%w %s", ErrDestinationRejected, ip)
	}
	return nil
}
