// Package hostnet runs the small test servers the probe tries to reach. The
// servers belong to this program and record which run reached them, so the
// host decides what got through, not the probe.
package hostnet

import (
	"bufio"
	"net"
	"net/netip"
	"strings"
	"sync"
	"time"
)

// Servers are the test targets. An empty address means: not available here.
type Servers struct {
	TCP4, TCP6, UDP4, Allowed, Neighbour string

	mu      sync.Mutex
	hits    map[string]bool
	closers []func() error
}

// Message is what the probe sends: "nonce run target".
func Message(nonce, run, target string) string { return nonce + " " + run + " " + target }

// Start opens the servers. nonce guards against stray connections.
func Start(nonce string) (*Servers, error) {
	s := &Servers{hits: map[string]bool{}}
	var err error
	if s.Allowed, err = s.tcp(nonce, "net.allowed", "127.0.0.1:0"); err != nil {
		return nil, err
	}
	if s.Neighbour, err = s.tcp(nonce, "net.neighbour", "127.0.0.1:0"); err != nil {
		s.Close()
		return nil, err
	}
	own4, own6 := ownAddrs()
	if own4.IsValid() {
		h := own4.String()
		s.TCP4, _ = s.tcp(nonce, "net.tcp4", net.JoinHostPort(h, "0"))
		s.UDP4, _ = s.udp(nonce, "net.udp4", net.JoinHostPort(h, "0"))
	}
	h6 := "::1" // no other IPv6 address: loopback still tests the IPv6 rules
	if own6.IsValid() {
		h6 = own6.String()
	}
	s.TCP6, _ = s.tcp(nonce, "net.tcp6", net.JoinHostPort(h6, "0"))
	return s, nil
}

func ownAddrs() (v4, v6 netip.Addr) {
	as, _ := net.InterfaceAddrs()
	for _, a := range as {
		p, err := netip.ParsePrefix(a.String())
		if err != nil {
			continue
		}
		ip := p.Addr().Unmap()
		if !ip.IsGlobalUnicast() {
			continue
		}
		if ip.Is4() && !v4.IsValid() {
			v4 = ip
		}
		if ip.Is6() && !v6.IsValid() {
			v6 = ip
		}
	}
	return
}

func (s *Servers) record(nonce, target, line string) bool {
	f := strings.Fields(line)
	if len(f) != 3 || f[0] != nonce || f[2] != target {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hits[f[1]+" "+target] = true
	return true
}

func (s *Servers) tcp(nonce, target, addr string) (string, error) {
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return "", err
	}
	s.closers = append(s.closers, l.Close)
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				c.SetDeadline(time.Now().Add(5 * time.Second))
				line, _ := bufio.NewReaderSize(c, 256).ReadSlice('\n')
				if s.record(nonce, target, string(line)) {
					c.Write([]byte("ok\n"))
				}
			}()
		}
	}()
	return l.Addr().String(), nil
}

func (s *Servers) udp(nonce, target, addr string) (string, error) {
	c, err := net.ListenPacket("udp", addr)
	if err != nil {
		return "", err
	}
	s.closers = append(s.closers, c.Close)
	go func() {
		b := make([]byte, 256)
		for {
			n, from, err := c.ReadFrom(b)
			if err != nil {
				if ne, ok := err.(net.Error); ok && ne.Timeout() || strings.Contains(err.Error(), "forcibly closed") {
					continue
				}
				return
			}
			if s.record(nonce, target, string(b[:n])) {
				c.WriteTo([]byte("ok\n"), from)
			}
		}
	}()
	return c.LocalAddr().String(), nil
}

// Reached reports whether the given run got through to target.
func (s *Servers) Reached(run, target string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hits[run+" "+target]
}

// Close stops all servers.
func (s *Servers) Close() {
	for _, c := range s.closers {
		c()
	}
}
