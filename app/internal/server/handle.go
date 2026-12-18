package server

import (
	"crypto/tls"
	"fmt"
	"net"
	"nex/internal/app"
	"nex/internal/proto/frame"
)

func handleConnection(a *app.App, conn net.Conn) {
	defer conn.Close()

	tlsConn, ok := conn.(*tls.Conn)
	if !ok {
		fmt.Println("Invalid TLS connection")
		return
	}

	if err := tlsConn.Handshake(); err != nil {
		fmt.Println("TLS handshake failed:", err)
		return
	}

	fmt.Println("TLS handshake successful!")

	f, err := frame.Read(tlsConn)
	if err != nil {
		fmt.Println("Frame reading failed:", err)
		return
	}

	items, err := frame.DecodeTelemetry(f)
	if err != nil {
		fmt.Println("Telemetry decoding failed:", err)
		return
	}

	fmt.Println("Telemetry received!")

	for _, item := range items {
		fmt.Println("Type:", item.Type)
		fmt.Println("Value:",  string(item.Value))
		
	}

}
