package proxy

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
)

// FastCGI constants
const (
	fcgiBeginRequest = 1
	fcgiEndRequest   = 3
	fcgiParams       = 4
	fcgiStdin        = 5
	fcgiStdout       = 6
	fcgiStderr       = 7
)

const (
	fcgiResponder = 1
)

// writeRecord writes a single FastCGI record.
func writeRecord(w io.Writer, recType byte, reqID uint16, content []byte) error {
	header := make([]byte, 8)
	header[0] = 1       // version
	header[1] = recType // type
	binary.BigEndian.PutUint16(header[2:4], reqID)
	binary.BigEndian.PutUint16(header[4:6], uint16(len(content)))
	header[6] = 0 // padding length
	header[7] = 0 // reserved

	if _, err := w.Write(header); err != nil {
		return err
	}
	if len(content) > 0 {
		if _, err := w.Write(content); err != nil {
			return err
		}
	}
	return nil
}

// encodeParamLength encodes the length of a parameter name or value.
func encodeParamLength(buf *bytes.Buffer, length int) {
	if length < 128 {
		buf.WriteByte(byte(length))
	} else {
		b := make([]byte, 4)
		binary.BigEndian.PutUint32(b, uint32(length)|(1<<31))
		buf.Write(b)
	}
}

// writeParams writes a set of parameters as FCGI_PARAMS records.
func writeParams(w io.Writer, reqID uint16, params map[string]string) error {
	var buf bytes.Buffer
	for k, v := range params {
		encodeParamLength(&buf, len(k))
		encodeParamLength(&buf, len(v))
		buf.WriteString(k)
		buf.WriteString(v)

		// Flush in chunks if buffer gets large
		if buf.Len() > 32768 {
			if err := writeRecord(w, fcgiParams, reqID, buf.Bytes()); err != nil {
				return err
			}
			buf.Reset()
		}
	}
	if buf.Len() > 0 {
		if err := writeRecord(w, fcgiParams, reqID, buf.Bytes()); err != nil {
			return err
		}
	}
	// Send empty PARAMS record to signal end of parameters
	return writeRecord(w, fcgiParams, reqID, nil)
}

// FastCGIProxy proxies HTTP requests to a FastCGI server (PHP-FPM).
type FastCGIProxy struct {
	network        string // "tcp" or "unix"
	address        string // "127.0.0.1:9000" or socket path
	scriptFilename string // path to Laravel/CI3 index.php
}

// NewFastCGIProxy creates a new FastCGIProxy.
func NewFastCGIProxy(network, address, scriptFilename string) *FastCGIProxy {
	return &FastCGIProxy{
		network:        network,
		address:        address,
		scriptFilename: scriptFilename,
	}
}

func (p *FastCGIProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := net.Dial(p.network, p.address)
	if err != nil {
		http.Error(w, fmt.Sprintf("FastCGI connection to %s failed: %v", p.address, err), http.StatusBadGateway)
		return
	}
	defer conn.Close()

	reqID := uint16(1)

	// 1. Send BEGIN_REQUEST
	beginBody := make([]byte, 8)
	binary.BigEndian.PutUint16(beginBody[0:2], fcgiResponder)
	beginBody[2] = 0 // flags (do not keep connection alive)
	if err := writeRecord(conn, fcgiBeginRequest, reqID, beginBody); err != nil {
		http.Error(w, "FastCGI begin request failed", http.StatusBadGateway)
		return
	}

	// 2. Prepare PARAMS
	params := make(map[string]string)
	params["SCRIPT_FILENAME"] = p.scriptFilename
	params["REQUEST_METHOD"] = r.Method
	params["REQUEST_URI"] = r.URL.RequestURI()
	params["DOCUMENT_URI"] = r.URL.Path
	params["QUERY_STRING"] = r.URL.RawQuery
	params["CONTENT_TYPE"] = r.Header.Get("Content-Type")
	params["CONTENT_LENGTH"] = r.Header.Get("Content-Length")
	params["GATEWAY_INTERFACE"] = "CGI/1.1"
	params["SERVER_SOFTWARE"] = "NGateX"
	params["SERVER_PROTOCOL"] = r.Proto

	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if ip == "" {
		ip = "127.0.0.1"
	}
	params["REMOTE_ADDR"] = ip
	params["REMOTE_PORT"] = "80"

	// Add HTTP headers
	for k, vv := range r.Header {
		name := "HTTP_" + strings.ReplaceAll(strings.ToUpper(k), "-", "_")
		params[name] = strings.Join(vv, ", ")
	}

	if err := writeParams(conn, reqID, params); err != nil {
		http.Error(w, "FastCGI params send failed", http.StatusBadGateway)
		return
	}

	// 3. Send STDIN body
	if r.ContentLength > 0 && r.Body != nil {
		buf := make([]byte, 32768)
		for {
			n, err := r.Body.Read(buf)
			if n > 0 {
				if err := writeRecord(conn, fcgiStdin, reqID, buf[:n]); err != nil {
					http.Error(w, "FastCGI stdin body send failed", http.StatusBadGateway)
					return
				}
			}
			if err == io.EOF {
				break
			}
			if err != nil {
				http.Error(w, "FastCGI body read failed", http.StatusBadGateway)
				return
			}
		}
	}
	// Send empty STDIN to signal end of body
	_ = writeRecord(conn, fcgiStdin, reqID, nil)

	// 4. Read response
	headerBuf := make([]byte, 8)
	var stdoutBuffer bytes.Buffer
	headersSent := false

	for {
		if _, err := io.ReadFull(conn, headerBuf); err != nil {
			if err == io.EOF {
				break
			}
			http.Error(w, "FastCGI response header read failed", http.StatusBadGateway)
			return
		}

		recType := headerBuf[1]
		contentLen := binary.BigEndian.Uint16(headerBuf[4:6])
		paddingLen := headerBuf[6]

		content := make([]byte, contentLen)
		if _, err := io.ReadFull(conn, content); err != nil {
			http.Error(w, "FastCGI response body read failed", http.StatusBadGateway)
			return
		}

		// Read padding
		if paddingLen > 0 {
			pad := make([]byte, paddingLen)
			_, _ = io.ReadFull(conn, pad)
		}

		if recType == fcgiStdout {
			if !headersSent {
				stdoutBuffer.Write(content)
				data := stdoutBuffer.Bytes()
				if idx := bytes.Index(data, []byte("\r\n\r\n")); idx != -1 {
					p.parseAndSendHeaders(w, data[:idx])
					w.Write(data[idx+4:])
					stdoutBuffer.Reset()
					headersSent = true
				} else if idx := bytes.Index(data, []byte("\n\n")); idx != -1 {
					p.parseAndSendHeaders(w, data[:idx])
					w.Write(data[idx+2:])
					stdoutBuffer.Reset()
					headersSent = true
				}
			} else {
				w.Write(content)
			}
		} else if recType == fcgiStderr {
			// FastCGI stderr logging
		} else if recType == fcgiEndRequest {
			break
		}
	}
}

func (p *FastCGIProxy) parseAndSendHeaders(w http.ResponseWriter, headerData []byte) {
	lines := strings.Split(string(headerData), "\n")
	statusCode := http.StatusOK

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])

		if strings.ToLower(key) == "status" {
			statusParts := strings.SplitN(val, " ", 2)
			if len(statusParts) > 0 {
				fmt.Sscanf(statusParts[0], "%d", &statusCode)
			}
		} else {
			w.Header().Add(key, val)
		}
	}
	w.WriteHeader(statusCode)
}
