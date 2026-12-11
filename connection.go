package netcrypt

import (
	"crypto/cipher"
	"net"
	"time"
)

type SecureConn struct {
	raw net.Conn

	payload    []byte
	sendCipher cipher.AEAD
	recvCipher cipher.AEAD
}

func CreateWithKey(k []byte, c net.Conn) (*SecureConn, error) {

}

func (s *SecureConn) Close() error {
	return s.raw.Close()
}

func (s *SecureConn) LocalAddr() net.Addr {
	return s.raw.LocalAddr()
}

func (s *SecureConn) RemoteAddr() net.Addr {
	return s.raw.RemoteAddr()
}

func (s *SecureConn) SetDeadline(t time.Time) error {
	return s.raw.SetDeadline(t)
}

func (s *SecureConn) SetReadDeadline(t time.Time) error {
	return s.raw.SetReadDeadline(t)
}

func (s *SecureConn) SetWriteDeadline(t time.Time) error {
	return s.raw.SetWriteDeadline(t)
}
