package main

import (
	"fmt"
	"net"
	"os"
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
	listener, err := net.Listen("tcp", "0.0.0.0:4221")
	if err != nil {
		fmt.Println("Failed to bind to port 4221")
		os.Exit(1)
	}

	conn, e := listener.Accept()
	defer conn.Close()

	buf := make([]byte, 1024)

	n, e := conn.Read(buf)

	if e != nil {
		fmt.Println("Failed to read from connection")
	}

	req := string(buf[0:n])
	request := strings.Split(req, "\r\n")

	request_line := request[0]

	rql_split := strings.Split(request_line, " ")

	//method := rql_split[0]
	target := rql_split[1]

	//host_line := request[1]
	//host := strings.Split(host_line, ": ")[1]

	if e != nil {
		fmt.Println("Error accepting connection: ", err.Error())
		os.Exit(1)
	}

	//buf := make([]byte, 1024)
	if target == "/" {
		conn.Write([]byte("HTTP/1.1 200 OK\r\n\r\n"))
	} else {
		conn.Write([]byte("HTTP/1.1 404 NOT FOUND\r\n\r\n"))
	}
}
