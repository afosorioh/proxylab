package proxy

import (
	"bytes"
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

func TestProxyForwardsDataInBothDirections(t *testing.T) {
	backendListener := startEchoServer(t)

	proxyListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf(
			"no se pudo iniciar el listener del proxy: %v",
			err,
		)
	}

	p := Proxy{
		TargetAddress: backendListener.Addr().String(),
		DialTimeout:   time.Second,
	}

	serveDone := make(chan error, 1)

	go func() {
		serveDone <- p.Serve(proxyListener)
	}()

	t.Cleanup(func() {
		_ = proxyListener.Close()

		serveErr := <-serveDone
		if serveErr != nil && !errors.Is(serveErr, net.ErrClosed) {
			t.Errorf(
				"Serve termino con un error inesperado: %v",
				serveErr,
			)
		}
	})

	clientConn, err := net.DialTimeout(
		"tcp",
		proxyListener.Addr().String(),
		time.Second,
	)
	if err != nil {
		t.Fatalf("no se pudo conectar al proxy: %v", err)
	}
	defer clientConn.Close()

	payload := []byte("hola a traves del proxy\n")

	if _, err := clientConn.Write(payload); err != nil {
		t.Fatalf("no se pudo enviar el mensaje: %v", err)
	}

	tcpClient, ok := clientConn.(*net.TCPConn)
	if !ok {
		t.Fatal("la conexion del cliente no es TCP")
	}

	if err := tcpClient.CloseWrite(); err != nil {
		t.Fatalf(
			"no se pudo cerrar la escritura del cliente: %v",
			err,
		)
	}

	response, err := io.ReadAll(clientConn)
	if err != nil {
		t.Fatalf("no se pudo leer la respuesta: %v", err)
	}

	if !bytes.Equal(response, payload) {
		t.Fatalf(
			"respuesta inesperada: se obtuvo %q; se esperaba %q",
			response,
			payload,
		)
	}
}

func startEchoServer(t *testing.T) net.Listener {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf(
			"no se pudo iniciar el servidor echo: %v",
			err,
		)
	}

	t.Cleanup(func() {
		_ = listener.Close()
	})

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}

			go func(conn net.Conn) {
				defer conn.Close()
				_, _ = io.Copy(conn, conn)
			}(conn)
		}
	}()

	return listener
}
