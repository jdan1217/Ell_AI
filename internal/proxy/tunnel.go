package proxy

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"sync"

	"github.com/jdan1217/Ell_AI/internal/cert"
)

func handleConnect(conn net.Conn, reader *bufio.Reader, req *http.Request) error {
	dest := req.Host
	upstream, err := net.Dial("tcp", dest)
	if err != nil {
		log.Printf("Failed to dial on connect: %v", err)
		return err
	}
	defer upstream.Close()
	_, err = fmt.Fprintf(conn, "HTTP/1.1 200 Connection Established\r\n\r\n")
	if err != nil {
		return err
	}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, err := io.Copy(upstream, reader)
		if err != nil && err != io.EOF {
			log.Printf("Error copying client data to upstream: %v", err)
		}
		if tcpConn, ok := upstream.(*net.TCPConn); ok {
			err = tcpConn.CloseWrite()
			if err != nil {
				log.Printf("Error with closing upstream write direction: %v", err)
			}
		}
	}()
	go func() {
		defer wg.Done()
		_, err := io.Copy(conn, upstream)
		if err != nil && err != io.EOF {
			log.Printf("Error copying upstream data to client: %v", err)
		}
		if tcpConn, ok := conn.(*net.TCPConn); ok {
			closeErr := tcpConn.CloseWrite()
			if closeErr != nil {
				log.Printf("Error with closing the client write direction: %v", closeErr)
			}
		}
	}()
	wg.Wait()
	return nil
}

func handleClientTLS(conn net.Conn, host string, authority *cert.Authority) (*tls.Conn, error) {
	hostCert, err := authority.GenerateHostCertificate(host)
	if err != nil {
		return nil, err
	}
	tlsConn := tls.Server(conn, &tls.Config{
		Certificates: []tls.Certificate{*hostCert},
	})
	err = tlsConn.Handshake()
	if err != nil {
		return nil, err
	}
	return tlsConn, nil
}
