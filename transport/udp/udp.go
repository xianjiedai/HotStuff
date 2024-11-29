package udp

import (
	"net"
	"sync"
	"time"

	"go.dedis.ch/cs438/transport"
	"golang.org/x/xerrors"
)

// It is advised to define a constant (max) size for all relevant byte buffers, e.g:
const bufSize = 65000

// NewUDP returns a new udp transport implementation.
func NewUDP() transport.Transport {
	return &UDP{}
}

// UDP implements a transport layer using UDP
//
// - implements transport.Transport
type UDP struct {
	sync.RWMutex
	transport.Transport
}

// CreateSocket implements transport.Transport
func (n *UDP) CreateSocket(address string) (transport.ClosableSocket, error) {
	udpAddress, addrErr := net.ResolveUDPAddr("udp", address)
	if addrErr != nil {
		return nil, xerrors.Errorf("address (%v) could not be resolved to udp address: %v", address, addrErr)
	}
	udpConn, err := net.ListenUDP("udp", udpAddress)
	if err != nil {
		return nil, xerrors.Errorf("udp socket listening error: %v", err)
	}

	return &Socket{
		udpConn: udpConn,
		ins:     packets{},
		outs:    packets{},
	}, nil
}

// Socket implements a network socket using UDP.
//
// - implements transport.Socket
// - implements transport.ClosableSocket
type Socket struct {
	sync.RWMutex
	udpConn *net.UDPConn
	ins     packets
	outs    packets
}

// Close implements transport.Socket. It returns an error if already closed.
func (s *Socket) Close() error {
	err := s.udpConn.Close()
	if err != nil {
		return xerrors.Errorf("error closing socket: %v", err)
	}
	return nil
}

// Send implements transport.Socket
func (s *Socket) Send(dest string, pkt transport.Packet, timeout time.Duration) error {
	s.RLock()
	defer s.RUnlock()

	udpAddr, addrErr := net.ResolveUDPAddr("udp", dest)
	if addrErr != nil {
		return xerrors.Errorf("UDP address resolve error: %v", addrErr)
	}
	outConn, errDial := net.DialUDP("udp", nil, udpAddr)
	if errDial != nil {
		return xerrors.Errorf("error setting deadline: %v", errDial)
	}
	defer outConn.Close()

	if timeout > 0 {
		errDeadline := outConn.SetDeadline(time.Now().Add(timeout))
		if errDeadline != nil {
			return xerrors.Errorf("error setting deadline: %v", errDeadline)
		}
	}

	outBuf, errMarshal := pkt.Marshal()
	if errMarshal != nil {
		return xerrors.Errorf("error marshalling buf: %v", errMarshal)
	}
	_, err := outConn.Write(outBuf)
	if err != nil {
		return xerrors.Errorf("error writing buf to udp connection: %v", err)
	}
	s.outs.add(pkt)

	return nil
}

// Recv implements transport.Socket. It blocks until a packet is received, or
// the timeout is reached. In the case the timeout is reached, return a
// TimeoutErr.
func (s *Socket) Recv(timeout time.Duration) (transport.Packet, error) {
	s.RLock()
	defer s.RUnlock()

	if timeout > 0 {
		errDeadline := s.udpConn.SetDeadline(time.Now().Add(timeout))
		if errDeadline != nil {
			return transport.Packet{}, transport.TimeoutError(timeout)
		}
	}
	buf := make([]byte, bufSize)
	bufLen, _, err := s.udpConn.ReadFromUDP(buf)

	if err != nil {
		return transport.Packet{}, transport.TimeoutError(timeout)
	}

	var pkt transport.Packet
	errUnmarshal := pkt.Unmarshal(buf[:bufLen])
	if errUnmarshal != nil {
		return transport.Packet{}, xerrors.Errorf("error unmarshalling buf: %v", errUnmarshal)
	}
	s.ins.add(pkt)
	return pkt, nil
}

// GetAddress implements transport.Socket. It returns the address assigned. Can
// be useful in the case one provided a :0 address, which makes the system use a
// random free port.
func (s *Socket) GetAddress() string {
	return s.udpConn.LocalAddr().String()
}

// GetIns implements transport.Socket
func (s *Socket) GetIns() []transport.Packet {
	return s.ins.getAll()
}

// GetOuts implements transport.Socket
func (s *Socket) GetOuts() []transport.Packet {
	return s.outs.getAll()
}

type packets struct {
	sync.Mutex
	data []transport.Packet
}

func (p *packets) add(pkt transport.Packet) {
	p.Lock()
	p.addUnsafe(pkt)
	p.Unlock()
}

func (p *packets) addUnsafe(pkt transport.Packet) {
	p.data = append(p.data, pkt.Copy())
}

func (p *packets) getAll() []transport.Packet {
	p.Lock()
	defer p.Unlock()

	res := make([]transport.Packet, len(p.data))

	for i, pkt := range p.data {
		res[i] = pkt.Copy()
	}

	return res
}
