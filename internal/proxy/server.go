package proxy

import (
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/jdan1217/Ell_AI/internal/config"
	"github.com/jdan1217/Ell_AI/internal/traffic"

	"bufio"
	"io"
	"log"
)

func StartServer(cfg *config.Config, history *traffic.History) error {
	proto := "tcp"
	host := cfg.Host
	port := cfg.Port
	address := fmt.Sprintf("%s:%d", host, port)
	listener, err := net.Listen(proto, address)
	if err != nil {
		return err
	}
	transport := newTransport()
	defer listener.Close()
	log.Printf("Listening using %s on address %s", proto, address)
	for {
		conn, err := listener.Accept()
		if err != nil {
			return err
		}
		go handleConnection(conn, transport, history)
	}
}

func handleConnection(conn net.Conn, transport *http.Transport, history *traffic.History) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	for {
		req, err := parseRequest(reader)
		if err != nil {
			if err != io.EOF {
				log.Printf("Failed to parse HTTP request: %v", err)
			}
			return
		}
		if req.Method == http.MethodConnect {
			if err := handleConnect(conn, reader, req); err != nil {
				log.Printf("CONNECT tunnel failed: %v", err)
			}
			return
		}
		req.RequestURI = ""
		requestData, err := traffic.NewRequestData(req)
		if err != nil {
			log.Printf("Failed to capture request: %v", err)
			return
		}
		start := time.Now()
		resp, err := forwardRequest(req, transport)
		duration := time.Since(start)
		if err != nil {
			log.Printf("Failed to forward request: %v", err)
			return
		}
		entry, err := traffic.NewTrafficEntry(requestData, resp, duration)
		if err != nil {
			log.Printf("Failed to create traffic entry: %v", err)
			return
		}
		history.Add(entry)
		log.Printf("Captured traffic entry: %s (%s)", entry.ID, entry.Duration)

		if req.Close {
			resp.Close = true
		}
		err = resp.Write(conn)
		resp.Body.Close()
		if err != nil {
			log.Printf("Failed to write response: %v", err)
			return
		}
		if req.Close || resp.Close {
			return
		}
		log.Printf("Connection made from %s", conn.RemoteAddr())
		log.Printf("HTTP Method: %s \n URL: %s", req.Method, req.URL.String())
		log.Printf("Request URL Scheme: %s", req.URL.Scheme)
		log.Printf("Request URL Host: %s", req.URL.Host)
		log.Printf("Request URL Path: %s", req.URL.Path)
		for name, values := range req.Header {
			for _, value := range values {
				log.Printf("Header : %s %s\n", name, value)
			}
		}
		log.Printf("Client requested connection close: %t", req.Close)
	}
}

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
