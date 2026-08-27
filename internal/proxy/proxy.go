package proxy

import (
	"io"
	"log"
	"net"
	"time"
)

type Proxy struct {
	TargetAddress string
	DialTimeout   time.Duration
}

type copyResult struct {
	direction string
	bytes     int64
	err       error
}

func (p Proxy) Serve(listener net.Listener) error {
	for {
		clientConn, err := listener.Accept()
		if err != nil {
			return err
		}

		go p.handleConnection(clientConn)
	}
}

func (p Proxy) handleConnection(clientConn net.Conn) {
	defer clientConn.Close()

	upstreamConn, err := net.DialTimeout(
		"tcp",
		p.TargetAddress,
		p.DialTimeout,
	)
	if err != nil {
		log.Printf(
			"no fue posible conectar con %s: %v",
			p.TargetAddress,
			err,
		)
		return
	}
	defer upstreamConn.Close()

	results := make(chan copyResult, 2)

	go copyStream(
		upstreamConn,
		clientConn,
		"cliente -> destino",
		results,
	)

	go copyStream(
		clientConn,
		upstreamConn,
		"destino -> cliente",
		results,
	)

	for i := 0; i < 2; i++ {
		result := <-results

		if result.err != nil {
			log.Printf(
				"copia %s finalizo con error: %v",
				result.direction,
				result.err,
			)
			continue
		}

		log.Printf(
			"copia %s finalizada: %d bytes",
			result.direction,
			result.bytes,
		)
	}
}

func copyStream(
	dst net.Conn,
	src net.Conn,
	direction string,
	results chan<- copyResult,
) {
	written, err := io.Copy(dst, src)

	if tcpConn, ok := dst.(*net.TCPConn); ok {
		_ = tcpConn.CloseWrite()
	}

	results <- copyResult{
		direction: direction,
		bytes:     written,
		err:       err,
	}
}
