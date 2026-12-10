package proxy

import (
	"bufio"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/jdan1217/Ell_AI/internal/cert"
	"github.com/jdan1217/Ell_AI/internal/traffic"
)

type bufferedConn struct {
	net.Conn
	reader *bufio.Reader
}

func (c *bufferedConn) Read(p []byte) (int, error) {
	return c.reader.Read(p)
}

func handleConnect(conn net.Conn, reader *bufio.Reader, req *http.Request, authority *cert.Authority, history *traffic.History) error {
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
	upstreamReader := bufio.NewReader(upstreamTLS)
	upstreamWriter := bufio.NewWriter(clientTLS)
	for {
		clientReq, err := http.ReadRequest(tlsReader)
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return fmt.Errorf("failed to read intercepted request: %w", err)
		}
		log.Printf("Intercepted request: %s %s", clientReq.Method, clientReq.URL)
		clientReq.RequestURI = ""

		requestData, err := traffic.NewRequestData(clientReq)
		if err != nil {
			return fmt.Errorf("failed to capture intercepted request: %w", err)
		}
		start := time.Now()
		err = clientReq.Write(upstreamTLS)
		if err != nil {
			return fmt.Errorf("failed to forward intercepted request: %w", err)
		}

		resp, err := http.ReadResponse(upstreamReader, clientReq)
		duration := time.Since(start)
		if err != nil {
			return fmt.Errorf("failed to read upstream response: %w", err)
		}
		newEntry, err := traffic.NewTrafficEntry(requestData, resp, duration)
		if err != nil {
			return fmt.Errorf("failed to create new traffic entry: %w", err)
		}
		history.Add(newEntry)
		log.Printf("Captured HTTPS traffic entry: %s (%s)", newEntry.ID, newEntry.Duration)

		err = resp.Write(upstreamWriter)
		if err != nil {
			return fmt.Errorf("failed to write upstream: %w", err)
		}
		err = upstreamWriter.Flush()
		if err != nil {
			return fmt.Errorf("failed to flush response to client: %w", err)
		}
		if err := resp.Body.Close(); err != nil {
			return fmt.Errorf("failed to close upstream response body: %w", err)
		}
		if clientReq.Close || resp.Close {
			return nil
		}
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
