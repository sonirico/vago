package streams

import (
	"context"
	"fmt"
	"net"
	"testing"

	"github.com/stretchr/testify/require"
)

type testPacketConns struct {
	receiver net.PacketConn
	sender   net.PacketConn
}

func newTestPacketConns(t *testing.T) testPacketConns {
	t.Helper()
	receiver, err := net.ListenPacket("udp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { require.ErrorIs(t, receiver.Close(), net.ErrClosed) })
	sender, err := net.ListenPacket("udp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sender.Close()) })
	return testPacketConns{receiver: receiver, sender: sender}
}

func (c testPacketConns) send(t *testing.T, data string) {
	t.Helper()
	_, err := c.sender.WriteTo([]byte(data), c.receiver.LocalAddr())
	require.NoError(t, err)
}

func TestPackets(t *testing.T) {
	t.Run("yields each datagram with the address it came from", func(t *testing.T) {
		t.Parallel()
		// Arrange
		conns := newTestPacketConns(t)
		stream := Packets(conns.receiver, 64)
		conns.send(t, "first")

		// Act
		ok := stream.Next(t.Context())

		// Assert
		require.True(t, ok)
		require.Equal(t, []byte("first"), stream.Data().Data)
		require.Equal(t, conns.sender.LocalAddr().String(), stream.Data().Addr.String())
		require.NoError(t, conns.receiver.Close())
	})

	t.Run("a datagram longer than maxBytes is cut to maxBytes", func(t *testing.T) {
		t.Parallel()
		// Arrange
		conns := newTestPacketConns(t)
		stream := Packets(conns.receiver, 4)
		conns.send(t, "abcdefgh")

		// Act
		ok := stream.Next(t.Context())

		// Assert
		require.True(t, ok)
		require.Equal(t, []byte("abcd"), stream.Data().Data)
		require.NoError(t, conns.receiver.Close())
	})

	t.Run("ends with net.ErrClosed when the connection is closed", func(t *testing.T) {
		t.Parallel()
		// Arrange
		conns := newTestPacketConns(t)
		stream := Packets(conns.receiver, 64)
		require.NoError(t, conns.receiver.Close())

		// Act
		ok := stream.Next(t.Context())

		// Assert
		require.False(t, ok)
		require.ErrorIs(t, stream.Err(), net.ErrClosed)
	})
}

// ExamplePackets reads the datagrams a UDP socket receives.
func ExamplePackets() {
	receiver, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	sender, err := net.Dial("udp", receiver.LocalAddr().String())
	if err != nil {
		panic(err)
	}
	if _, err := sender.Write([]byte("ping")); err != nil {
		panic(err)
	}

	stream := Packets(receiver, 1500)
	if stream.Next(context.Background()) {
		fmt.Println(string(stream.Data().Data))
	}
	// Output:
	// ping
}
