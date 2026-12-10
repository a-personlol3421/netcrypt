package netcrypt

import (
	"crypto/cipher"
	"net"
)

type SecureConn struct {
	raw     net.Conn
	payload []byte

	send cipher.AEAD
	recv cipher.AEAD
}

func (s *SecureConn) Close() error {
	s.raw.Close()

	clear(s.payload)

}
