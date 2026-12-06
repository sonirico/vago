package streams

import (
	"context"
	"net"
)

// Packet is one datagram and the address it came from.
type Packet struct {
	Data []byte
	Addr net.Addr
}

// Packets returns a ReadStream of the datagrams conn receives, one per Next:
// UDP, raw IP, a Unix datagram socket. A datagram longer than maxBytes is cut
// to maxBytes. A Next that waits for a datagram does not see ctx: close conn
// or set its read deadline to stop it. The caller owns conn and closes it.
func Packets(conn net.PacketConn, maxBytes int) ReadStream[Packet] {
	return Read(func(context.Context) (Packet, error) {
		data := make([]byte, maxBytes)
		n, addr, err := conn.ReadFrom(data)
		if err != nil {
			return Packet{}, err
		}
		return Packet{Data: data[:n], Addr: addr}, nil
	})
}
