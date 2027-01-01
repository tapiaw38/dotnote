package lookupdial

import (
	"context"
	"encoding/binary"
	"net"
	"testing"
	"time"
)

func TestDialContextUsesIPv4WhenIPv6DoesNotRespond(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr == nil {
			_ = conn.Close()
		}
	}()
	_, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	dns, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer dns.Close()
	go serveDualDNS(dns)
	restore := replaceDial(func(ctx context.Context, network, address string) (net.Conn, error) {
		dialer := net.Dialer{
			Timeout: 30 * time.Second,
			Resolver: &net.Resolver{
				PreferGo: true,
				Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
					var d net.Dialer
					return d.DialContext(ctx, "udp", dns.LocalAddr().String())
				},
			},
		}
		return dialer.DialContext(ctx, network, address)
	})
	defer restore()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	started := time.Now()
	conn, err := DialContext(ctx, "tcp", net.JoinHostPort("dual.test", port))
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
	if time.Since(started) > 3*time.Second {
		t.Fatal("unreachable IPv6 delayed the IPv4 connection")
	}
}

func serveDualDNS(conn net.PacketConn) {
	buf := make([]byte, 512)
	for {
		n, addr, err := conn.ReadFrom(buf)
		if err != nil {
			return
		}
		reply := dnsReply(buf[:n])
		if len(reply) > 0 {
			_, _ = conn.WriteTo(reply, addr)
		}
	}
}

func dnsReply(query []byte) []byte {
	if len(query) < 12 {
		return nil
	}
	offset := 12
	for offset < len(query) && query[offset] != 0 {
		offset += int(query[offset]) + 1
	}
	if offset+5 > len(query) {
		return nil
	}
	question := query[12 : offset+5]
	qtype := binary.BigEndian.Uint16(query[offset+1 : offset+3])
	reply := make([]byte, 12)
	copy(reply, query[:2])
	binary.BigEndian.PutUint16(reply[2:], 0x8180)
	binary.BigEndian.PutUint16(reply[4:], 1)
	reply = append(reply, question...)
	switch qtype {
	case 1:
		binary.BigEndian.PutUint16(reply[6:], 1)
		reply = append(reply, 0xc0, 0x0c, 0, 1, 0, 1, 0, 0, 0, 30, 0, 4, 127, 0, 0, 1)
	case 28:
		binary.BigEndian.PutUint16(reply[6:], 1)
		reply = append(reply, 0xc0, 0x0c, 0, 28, 0, 1, 0, 0, 0, 30, 0, 16)
		reply = append(reply, net.ParseIP("2001:db8::1").To16()...)
	}
	return reply
}
