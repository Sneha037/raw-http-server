package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func main() {
	listener, err := net.Listen("tcp", "0.0.0.0:4221")
	if err != nil {
		fmt.Fprintln(os.Stderr, "Failed to bind to port 4221:", err)
		os.Exit(1)
	}
	defer listener.Close()

	fmt.Println("Listening on :4221")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error accepting connection:", err)
			continue // don't kill the whole server on one bad accept
		}
		go handleConnection(conn)
	}
}

// -------------------------------------------------------------------
// Request / Response types
// -------------------------------------------------------------------

// Request holds the parsed HTTP request.
type Request struct {
	Method  string
	Target  string
	Version string
	Headers map[string]string // canonical lower-case keys
	Body    []byte
}

// Response is a minimal builder for HTTP responses.
type Response struct {
	Status  int
	Headers map[string]string
	Body    []byte
}

func newResponse(status int) *Response {
	return &Response{
		Status:  status,
		Headers: make(map[string]string),
	}
}

// statusText returns the reason phrase for common status codes.
func statusText(code int) string {
	switch code {
	case 200:
		return "OK"
	case 201:
		return "Created"
	case 404:
		return "Not Found"
	case 500:
		return "Internal Server Error"
	default:
		return "Unknown"
	}
}

// writeTo serialises the response onto the connection.
// Headers and body are written in two separate Write calls so that a
// binary body (e.g. gzip) is never treated as a string.
func (r *Response) writeTo(conn net.Conn) error {
	var sb strings.Builder
	fmt.Fprintf(&sb, "HTTP/1.1 %d %s\r\n", r.Status, statusText(r.Status))
	for k, v := range r.Headers {
		fmt.Fprintf(&sb, "%s: %s\r\n", k, v)
	}
	sb.WriteString("\r\n")

	if _, err := io.WriteString(conn, sb.String()); err != nil {
		return err
	}
	if len(r.Body) > 0 {
		if _, err := conn.Write(r.Body); err != nil {
			return err
		}
	}
	return nil
}

// -------------------------------------------------------------------
// Connection handler — persistent connections
// -------------------------------------------------------------------

func handleConnection(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)

	for {
		req, err := parseRequest(reader)
		if err != nil {
			// EOF means the client closed the connection cleanly.
			if err != io.EOF {
				fmt.Fprintln(os.Stderr, "parse error:", err)
			}
			return
		}

		resp := route(req)

		// Honour "Connection: close" from the client.
		closeAfter := strings.EqualFold(req.Headers["connection"], "close")
		if closeAfter {
			resp.Headers["Connection"] = "close"
		}

		if err := resp.writeTo(conn); err != nil {
			fmt.Fprintln(os.Stderr, "write error:", err)
			return
		}

		if closeAfter {
			return
		}
	}
}

// -------------------------------------------------------------------
// HTTP parser
// -------------------------------------------------------------------

// parseRequest reads exactly one HTTP request from reader.
// It handles the request line, all headers, and the body (via Content-Length).
func parseRequest(r *bufio.Reader) (*Request, error) {
	// --- request line ---
	line, err := readLine(r)
	if err != nil {
		return nil, err
	}
	parts := strings.SplitN(line, " ", 3)
	if len(parts) != 3 {
		return nil, fmt.Errorf("malformed request line: %q", line)
	}

	req := &Request{
		Method:  parts[0],
		Target:  parts[1],
		Version: parts[2],
		Headers: make(map[string]string),
	}

	// --- headers ---
	// Read until blank line (\r\n on its own).
	for {
		line, err := readLine(r)
		if err != nil {
			return nil, err
		}
		if line == "" {
			break // end of headers
		}
		idx := strings.IndexByte(line, ':')
		if idx < 0 {
			continue // ignore malformed header lines
		}
		key := strings.ToLower(strings.TrimSpace(line[:idx]))
		val := strings.TrimSpace(line[idx+1:])
		req.Headers[key] = val
	}

	// --- body (only if Content-Length is present) ---
	if cl, ok := req.Headers["content-length"]; ok {
		n, err := strconv.Atoi(cl)
		if err != nil {
			return nil, fmt.Errorf("invalid Content-Length: %s", cl)
		}
		req.Body = make([]byte, n)
		if _, err := io.ReadFull(r, req.Body); err != nil {
			return nil, fmt.Errorf("reading body: %w", err)
		}
	}

	return req, nil
}

// readLine reads one CRLF-terminated line and returns it without the terminator.
func readLine(r *bufio.Reader) (string, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

// -------------------------------------------------------------------
// Router
// -------------------------------------------------------------------

func route(req *Request) *Response {
	switch {
	case req.Method == "GET" && req.Target == "/":
		return newResponse(200)

	case req.Method == "GET" && strings.HasPrefix(req.Target, "/echo/"):
		return handleEcho(req)

	case req.Method == "GET" && req.Target == "/user-agent":
		return handleUserAgent(req)

	case req.Method == "GET" && strings.HasPrefix(req.Target, "/files/"):
		return handleGetFile(req)

	case req.Method == "POST" && strings.HasPrefix(req.Target, "/files/"):
		return handlePostFile(req)

	default:
		return newResponse(404)
	}
}

// -------------------------------------------------------------------
// Handlers
// -------------------------------------------------------------------

func handleEcho(req *Request) *Response {
	body := []byte(req.Target[len("/echo/"):])

	resp := newResponse(200)
	resp.Headers["Content-Type"] = "text/plain"

	// Check whether the client accepts gzip.
	if acceptsGzip(req.Headers["accept-encoding"]) {
		compressed, err := gzipCompress(body)
		if err != nil {
			fmt.Fprintln(os.Stderr, "gzip error:", err)
			return newResponse(500)
		}
		resp.Headers["Content-Encoding"] = "gzip"
		resp.Body = compressed
	} else {
		resp.Body = body
	}

	resp.Headers["Content-Length"] = strconv.Itoa(len(resp.Body))
	return resp
}

func handleUserAgent(req *Request) *Response {
	ua := req.Headers["user-agent"]
	body := []byte(ua)

	resp := newResponse(200)
	resp.Headers["Content-Type"] = "text/plain"
	resp.Headers["Content-Length"] = strconv.Itoa(len(body))
	resp.Body = body
	return resp
}

func handleGetFile(req *Request) *Response {
	path := filePath(req.Target[len("/files/"):])

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return newResponse(404)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "read file error:", err)
		return newResponse(500)
	}

	resp := newResponse(200)
	resp.Headers["Content-Type"] = "application/octet-stream"
	resp.Headers["Content-Length"] = strconv.Itoa(len(data))
	resp.Body = data
	return resp
}

func handlePostFile(req *Request) *Response {
	path := filePath(req.Target[len("/files/"):])

	if err := os.WriteFile(path, req.Body, 0644); err != nil {
		fmt.Fprintln(os.Stderr, "write file error:", err)
		return newResponse(500)
	}
	return newResponse(201)
}

// -------------------------------------------------------------------
// Helpers
// -------------------------------------------------------------------

// filePath joins the CLI-supplied directory with the requested filename.
// os.Args[2] is the --directory flag value passed by Codecrafters.
func filePath(name string) string {
	dir := ""
	if len(os.Args) >= 3 {
		dir = os.Args[2]
	}
	return filepath.Join(dir, name)
}

// acceptsGzip reports whether the Accept-Encoding header includes "gzip".
func acceptsGzip(header string) bool {
	for _, enc := range strings.Split(header, ",") {
		if strings.TrimSpace(enc) == "gzip" {
			return true
		}
	}
	return false
}

// gzipCompress compresses data and returns the result as a []byte.
// Keeping everything as []byte avoids any string conversion of binary data.
func gzipCompress(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	if _, err := w.Write(data); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
