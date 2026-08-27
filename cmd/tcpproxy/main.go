package main

import (
	"flag"
	"log"
	"net"
	"time"

	"github.com/afosorioh/proxy-lab/internal/proxy"
)

func main() {
	listenAddress := flag.String(
		"listen",
		"127.0.0.1:9000",
		"direccion local de escucha",
	)

	targetAddress := flag.String(
		"target",
		"127.0.0.1:8000",
		"direccion TCP de destino",
	)

	dialTimeout := flag.Duration(
		"dial-timeout",
		5*time.Second,
		"tiempo maximo para conectar al destino",
	)

	flag.Parse()

	listener, err := net.Listen("tcp", *listenAddress)
	if err != nil {
		log.Fatalf(
			"no fue posible escuchar en %s: %v",
			*listenAddress,
			err,
		)
	}
	defer listener.Close()

	log.Printf(
		"proxy escuchando en %s y reenviando hacia %s",
		*listenAddress,
		*targetAddress,
	)

	p := proxy.Proxy{
		TargetAddress: *targetAddress,
		DialTimeout:   *dialTimeout,
	}

	if err := p.Serve(listener); err != nil {
		log.Fatalf("el proxy se detuvo: %v", err)
	}
}
