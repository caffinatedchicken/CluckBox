package hostnet

import (
	"net"
	"testing"
	"time"
)

func send(t *testing.T, network, addr, msg string) {
	t.Helper()
	c, err := net.Dial(network, addr)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(time.Second))
	c.Write([]byte(msg + "\n"))
	c.Read(make([]byte, 8))
}

func TestRecordsOnlyTheRightRun(t *testing.T) {
	s, err := Start("abc")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	send(t, "tcp", s.Allowed, Message("abc", "control", "net.allowed"))
	if !s.Reached("control", "net.allowed") {
		t.Error("hit not recorded")
	}
	if s.Reached("box", "net.allowed") {
		t.Error("hit counted for the wrong run")
	}
	send(t, "tcp", s.Neighbour, Message("other", "box", "net.neighbour"))
	send(t, "tcp", s.Neighbour, Message("abc", "box", "net.allowed"))
	if s.Reached("box", "net.neighbour") || s.Reached("box", "net.allowed") {
		t.Error("foreign message counted")
	}
	if s.UDP4 != "" {
		send(t, "udp", s.UDP4, Message("abc", "box", "net.udp4"))
		if !s.Reached("box", "net.udp4") {
			t.Error("UDP hit not recorded")
		}
	}
}
