
package tls

import (
	"crypto/tls"
	"crypto/x509"
	"os"
)

func Dial(addr, serverName, caFile string) (*tls.Conn, error) {
	caCert, err := os.ReadFile(caFile)
	if err != nil {
		return nil, err
	}

	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(caCert) {
		return nil, os.ErrInvalid
	}

	cfg := &tls.Config{
		MinVersion: tls.VersionTLS13,
		MaxVersion: tls.VersionTLS13,
		ServerName: serverName,
		RootCAs:    roots,
	}

	return tls.Dial("tcp", addr, cfg)
}
