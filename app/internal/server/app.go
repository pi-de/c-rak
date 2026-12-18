
package server

import (
	"fmt"
	"nex/internal/app"
	"nex/internal/config"
	tls "nex/internal/security/tls"
)

func Start(a *app.App) error {
	cfg, err := config.LoadConfig()
	if err != nil {
		return err
	}

	address := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	fmt.Println("Starting TLS server on", address)

	listener, err := tls.Listen(
		address,
		cfg.TLSCert,
		cfg.TLSKey,
	)
	
	if err != nil {
		return err
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}

		go handleConnection(a, conn)
	}
}

