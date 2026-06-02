package main

import (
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
