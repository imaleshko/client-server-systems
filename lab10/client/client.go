package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	"lab10/protocol"
)

const (
	address                 = "127.0.0.1:8080"
	dialTimeout             = 2 * time.Second
	clientConnectionTimeout = 5 * time.Second
)

func main() {
	fmt.Println("Встановлення зʼєднання")

	conn := dialConnection()
	defer func() {
		if conn != nil {
			closeConnection(conn)
		}
	}()

	fmt.Println("Зʼєднання встановлено")

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("Введіть вираз або exit для завершення")
		if !scanner.Scan() {
			return
		}
		input := strings.TrimSpace(scanner.Text())
		if input == "exit" {
			return
		}
		if input == "" {
			continue
		}

		response, err := sendRequest(conn, input)
		if err != nil {
			closeConnection(conn)
			conn = nil
			conn = dialConnection()
			response, err = sendRequest(conn, input)
			if err != nil {
				fmt.Println("Помилка:", err)
				return
			}
		}

		if response.Error != "" {
			fmt.Println("Помилка сервера:", response.Error)
			continue
		}

		fmt.Println("Результат:", response.Result)
	}
}

func dialConnection() net.Conn {
	conn, err := net.DialTimeout("tcp", address, dialTimeout)
	if err != nil {
		panic("Помилка встановлення зʼєднання: " + err.Error())
	}
	return conn
}

func closeConnection(conn net.Conn) {
	err := conn.Close()
	if err != nil {
		fmt.Println("Помилка закриття зʼєднання:", err)
		return
	}
	fmt.Println("Зʼєднання закрито")
}

func sendRequest(conn net.Conn, input string) (protocol.Response, error) {
	errSend := protocol.SendMessage(conn, protocol.Request{Expression: input})
	if errSend != nil {
		return protocol.Response{}, fmt.Errorf("надсилання: %w", errSend)
	}

	errDeadline := conn.SetReadDeadline(time.Now().Add(clientConnectionTimeout))
	if errDeadline != nil {
		return protocol.Response{}, fmt.Errorf("встановлення дедлайну: %w", errDeadline)
	}

	response, errResponse := protocol.ReceiveMessage[protocol.Response](conn)
	if errResponse != nil {
		return protocol.Response{}, fmt.Errorf("отримання відповіді: %w", errResponse)
	}

	return response, nil
}
