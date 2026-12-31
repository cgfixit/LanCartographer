package gui

import (
	"slices"

	"github.com/local/lancartographer/internal/model"
	"github.com/local/lancartographer/internal/scan"
)

// hostStore is owned by the Fyne UI thread. Port and share events add
// observations to a host, and EventHostFound replaces the record.
type hostStore struct {
	hosts map[string]model.Host
}

func newHostStore() *hostStore {
	return &hostStore{hosts: map[string]model.Host{}}
}

// apply folds one host observation into the store.
func (s *hostStore) apply(ev scan.Event) {
	ip := ev.Host.IP.String()
	host := s.hosts[ip]
	switch ev.Kind {
	case scan.EventHostFound:
		ev.Host.Alive = ev.Host.Alive || host.Alive
		s.hosts[ip] = ev.Host
	case scan.EventPortFound, scan.EventShareFound:
		host.IP = ev.Host.IP
		host.Ports = append(host.Ports, ev.Host.Ports...)
		host.Shares = append(host.Shares, ev.Host.Shares...)
		host.Alive = host.Alive || len(ev.Host.Ports)+len(ev.Host.Shares) > 0
		s.hosts[ip] = host
	}
}

// set replaces the inventory wholesale (Load Favorites path) — no merge.
func (s *hostStore) set(hosts []model.Host) {
	s.hosts = make(map[string]model.Host, len(hosts))
	for _, h := range hosts {
		key := h.IP.String()
		if _, dup := s.hosts[key]; dup {
			continue
		}
		s.hosts[key] = h
	}
}

// snapshot returns a copy of every host in IP order for persistence.
func (s *hostStore) snapshot() []model.Host {
	out := s.copyHosts()
	slices.SortFunc(out, func(a, b model.Host) int { return a.IP.Compare(b.IP) })
	return out
}

// copyHosts returns a slice of host records in unspecified order.
func (s *hostStore) copyHosts() []model.Host {
	out := make([]model.Host, 0, len(s.hosts))
	for _, h := range s.hosts {
		out = append(out, h)
	}
	return out
}

// get returns a copy of one host's record, ok=false when unknown.
func (s *hostStore) get(ip string) (model.Host, bool) {
	h, ok := s.hosts[ip]
	return h, ok
}

// len reports how many host records the store holds.
func (s *hostStore) len() int {
	return len(s.hosts)
}

// counts returns (hosts, open ports, shares) for the status bar.
func (s *hostStore) counts() (hosts, openPorts, shares int) {
	for _, h := range s.hosts {
		hosts++
		for _, p := range h.Ports {
			if p.State == model.PortOpen {
				openPorts++
			}
		}
		for _, share := range h.Shares {
			if !model.IsSharesAccessDenied(share) {
				shares++
			}
		}
	}
	return hosts, openPorts, shares
}
