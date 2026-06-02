/*package main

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

/*import (
	"bytes"
	"compress/gzip"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Ensures gofmt doesn't remove the "net" and "os" imports above (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

	// TODO: Uncomment the code below to pass the first stage
	//

	/*reader := bufio.NewReader(os.Stdin)

	input, err := reader.ReadString('\n')

	if err != nil {
		fmt.Println("Could not read from stdin: ", err.Error())
		os.Exit(0)
	}
*/
/*
	listener, err := net.Listen("tcp", "0.0.0.0:4221")
	if err != nil {
		fmt.Println("Failed to bind to port 4221")
		os.Exit(1)
	}

	for {

		conn, e := listener.Accept()
		if e != nil {
			fmt.Println("Error accepting connection: ", e.Error())
			os.Exit(1)
		}

		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	fg := false
	for {
		defer conn.Close()

		buf := make([]byte, 1024)

		n, er := conn.Read(buf)

		if er != nil {
			fmt.Println("Failed to read from connection")
			continue
		}

		req := string(buf[0:n])
		request := strings.Split(req, "\r\n")

		request_line := request[0]

		rql_split := strings.Split(request_line, " ")

		//method := rql_split[0]
		method := rql_split[0]
		target := rql_split[1]
		version := strings.TrimSpace(rql_split[2])

		//host_line := request[1]
		//host := strings.Split(host_line, ": ")[1]
		if method == "GET" {
			if strings.HasPrefix(target, "/files") {
				dir := os.Args[2]
				m := len("/files")
				//mn := strings.TrimSpace(target)

				fileName := target[m:]

				_, err := os.Stat(filepath.Join(dir, fileName))

				if err != nil {
					//if errors.Is(err, os.ErrNotExist) {
					conn.Write([]byte("HTTP/1.1 404 Not Found\r\n\r\n"))
					//}
				} else {
					fileContent, _ := os.ReadFile(filepath.Join(dir, fileName))

					content_type := "Content-Type: application/octet-stream"
					content_length := strings.Join([]string{"Content-Length:", strconv.Itoa(len(string(fileContent)))}, " ")

					status := "200 OK"

					status_line := strings.Join([]string{version, status}, " ")

					headers := strings.Join([]string{content_type, content_length}, "\r\n")

					res := strings.Join([]string{status_line, headers}, "\r\n")

					for _, header := range request {
						if strings.HasPrefix(header, "Connection: close") {
							fg = true
							break
						}
					}

					response := ""

					if fg {
						response = strings.Join([]string{res, "Connection: close"}, "\r\n")
						response = strings.Join([]string{response, string(fileContent)}, "\r\n\r\n")
					} else {
						response = strings.Join([]string{res, string(fileContent)}, "\r\n\r\n")
					}

					conn.Write([]byte(response))
				}

			} else if strings.HasPrefix(target, "/echo") {
				m := len("/echo/")
				mn := len(strings.TrimSpace(target))

				//n := len(request)

				body := target[m:mn]
				fmt.Println(body)
				fmt.Println(mn - m)

				//encoding := request[n-1]

				content_type := "Content-Type: text/plain"
				content_length := strings.Join([]string{"Content-Length:", strconv.Itoa(mn - m)}, " ")

				fmt.Println(content_type, content_length)
				status := "200 OK"

				// Forming the response

				status_line := strings.Join([]string{version, status}, " ")

				flag := false
				flag2 := false

				for _, line := range request {
					if strings.HasPrefix(line, "Accept-Encoding") {
						encoding := strings.Split(strings.TrimSpace(strings.Split(line, ": ")[1]), ",")
						for _, v := range encoding {
							if strings.TrimSpace(v) == "gzip" {
								flag2 = true
							}
						}
						if flag2 {
							content_encoding := "Content-Encoding: gzip"
							var buf bytes.Buffer
							zw := gzip.NewWriter(&buf)

							_, _ = zw.Write([]byte(body))

							zw.Close()

							l := len(buf.Bytes())
							body = string(buf.Bytes())
							content_length = strings.Join([]string{"Content-Length:", strconv.Itoa(l)}, " ")

							status_line = strings.Join([]string{status_line, content_type, content_encoding, content_length}, "\r\n")
						} else if strings.TrimSpace(strings.Split(line, " ")[1]) == "invalid-encoding" {
							headers := strings.Join([]string{content_type, content_length}, "\r\n")

							status_line = strings.Join([]string{status_line, headers}, "\r\n")
						}
						flag = true
						break
					}
				}
				if !flag {
					headers := strings.Join([]string{content_type, content_length}, "\r\n")

					status_line = strings.Join([]string{status_line, headers}, "\r\n")
				}

				for _, header := range request {
					if strings.HasPrefix(header, "Connection: close") {
						fg = true
						break
					}
				}

				response := ""

				if fg {
					response = strings.Join([]string{status_line, "Connection: close"}, "\r\n")
					response = strings.Join([]string{response, body}, "\r\n\r\n")
				} else {
					response = strings.Join([]string{status_line, body}, "\r\n\r\n")
				}

				//response := strings.Join([]string{status_line, body}, "\r\n\r\n")

				fmt.Println(response)

				//buf := make([]byte, 1024)
				conn.Write([]byte(response))
			} else if strings.HasPrefix(target, "/user-agent") {
				content_type := "Content-Type: text/plain"
				user_agent := strings.TrimSpace(strings.Split(request[2], " ")[1])
				content_length := strings.Join([]string{"Content-Length:", strconv.Itoa(len(user_agent))}, " ")

				fmt.Println(content_type, content_length)

				status := "200 OK"

				// Forming the response

				status_line := strings.Join([]string{version, status}, " ")

				headers := strings.Join([]string{content_type, content_length}, "\r\n")

				res := strings.Join([]string{status_line, headers}, "\r\n")

				for _, header := range request {
					if strings.HasPrefix(header, "Connection: close") {
						fg = true
						break
					}
				}

				response := ""

				if fg {
					response = strings.Join([]string{res, "Connection: close"}, "\r\n")
					response = strings.Join([]string{response, user_agent}, "\r\n\r\n")
				} else {
					response = strings.Join([]string{res, user_agent}, "\r\n\r\n")
				}

				//response := strings.Join([]string{res, user_agent}, "\r\n\r\n")
				conn.Write([]byte(response))

			} else if target == "/" {
				conn.Write([]byte("HTTP/1.1 200 OK\r\n\r\n"))
			} else {
				conn.Write([]byte("HTTP/1.1 404 Not Found\r\n\r\n"))
			}
		} else if method == "POST" {
			dir := os.Args[2]
			//req_content_type := request[4]

			n := len(request)

			//if req_content_type == "Content-Type: application/octet-stream" {
			file, _ := os.Create(filepath.Join(dir, target[len("/files"):]))

			defer file.Close()

			file.Write([]byte(request[n-1]))

			conn.Write([]byte("HTTP/1.1 201 Created\r\n\r\n"))
			//}
		}

		if fg {
			conn.Close()
			return
		}
	}
}
*/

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

// -------------------------------------------------------------------
// Entry point
// -------------------------------------------------------------------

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
