package main

import (
	"fmt"
	"net"
)

func main() {

	listener, err := net.Listen("tcp", ":8080")
	if err != nil {

		fmt.Println("Ошибка", err)

	}

	defer listener.Close()

	fmt.Println("сервер запущен")

	for {

		conn, err := listener.Accept()

		if err != nil {

			fmt.Println("ошибка соиденения", err)
			continue
		}
		go handleConnection(conn)
	}

}

func handleConnection(conn net.Conn) {
	answ := "да. бляяяя иди нахуй пидор"
	conn.Write([]byte(answ))
	defer conn.Close()
	buffer := make([]byte, 1024)
	n, err := conn.Read(buffer)
	if err != nil {
		fmt.Println("ошибка чтения", err)
		return
	}
	clientMsg := string(buffer[:n])
	fmt.Println("клиент сказал: ", clientMsg)
	fmt.Println("сервер сказал: ", answ)

	response := "я твой рот ебал\n"
	conn.Write([]byte(response))

}
