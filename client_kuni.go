package main

import (
	"fmt"
	"net"
)

func main() {

	conn, _ := net.Dial("tcp", "localhost:8080")

	conn.Write([]byte("Сосал?\n"))

	buffer := make([]byte, 1024)
	n, _ := conn.Read(buffer)
	fmt.Print("Сервер ответил: ", string(buffer[:n]))

	conn.Close()
}
