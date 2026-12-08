package proxy

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"log"
	"net"
	"net/http"

	"github.com/jdan1217/Ell_AI/internal/cert"
)

type bufferedConn struct {
	net.Conn
	reader *bufio.Reader
}

func (c *bufferedConn) Read(p []byte) (int, error) {
	return c.reader.Read(p)
}

func handleConnect(conn net.Conn, reader *bufio.Reader, req *http.Request, authority *cert.Authority) error {
	dest := req.Host
	buffCon := &bufferedConn{
		Conn:   conn,
		reader: reader,
	}
	_, err := fmt.Fprintf(conn, "HTTP/1.1 200 Connection Established\r\n\r\n")
	if err != nil {
		return err
	}
	host, _, err := net.SplitHostPort(dest)
	if err != nil {
		return err
	}

	clientTLS, err := handleClientTLS(buffCon, host, authority)
	if err != nil {
		return fmt.Errorf("client TLS handshake failed: %w", err)
	}
	log.Println("Client TLS handshake successful")
	defer clientTLS.Close()
	upstreamTLS, err := handleUpstreamTLS(dest)
	if err != nil {
		return fmt.Errorf("upstream TLS failed: %w", err)
	}
	defer upstreamTLS.Close()
	tlsReader := bufio.NewReader(clientTLS)
	log.Println("Waiting for intercepted HTTP request")
	clientReq, err := http.ReadRequest(tlsReader)
	if err != nil {
		return fmt.Errorf("failed to read intercepted request: %w", err)
	}
	log.Printf("Intercepted request: %s %s", clientReq.Method, clientReq.URL)
	err = clientReq.Write(upstreamTLS)
	if err != nil {
		return fmt.Errorf("failed to forward intercepted request: %w", err)
	}
	upstreamReader := bufio.NewReader(upstreamTLS)
	resp, err := http.ReadResponse(upstreamReader, clientReq)
	if err != nil {
		return fmt.Errorf("failed to read upstream response: %w", err)
	}
	defer resp.Body.Close()
	upstreamWriter := bufio.NewWriter(clientTLS)
	err = resp.Write(upstreamWriter)
	if err != nil {
		return fmt.Errorf("failed to write upstream: %w", err)
	}
	err = upstreamWriter.Flush()
	if err != nil {
		return fmt.Errorf("failed to flush response to client: %w", err)
	}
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

func handleUpstreamTLS(host string) (*tls.Conn, error) {
	dest, _, err := net.SplitHostPort(host)
	if err != nil {
		return nil, err
	}
	conn, err := tls.Dial("tcp", host, &tls.Config{ServerName: dest})
	if err != nil {
		return nil, err
	}
	return conn, nil
}
