package main

import (
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"os"
	"time"

	"github.com/expr-lang/expr"

	"lab10/protocol"
)

const (
	address                 = "127.0.0.1:8080"
	serverConnectionTimeout = 60 * time.Second
)

func main() {
	fmt.Println("Запуск сервера")

	listener, errOpen := net.Listen("tcp", address)
	if errOpen != nil {
		panic("Помилка запуску слухача: " + errOpen.Error())
	}
	defer func() {
		errClose := listener.Close()
		if errClose != nil {
			fmt.Println("Помилка закриття слухача:", errClose)
		}
	}()

	fmt.Println("Сервер запущено на", address)
	for {
		conn, errAccept := listener.Accept()
		if errAccept != nil {
			fmt.Println("Помилка встановлення зʼєднання:", errAccept)
			continue
		}
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	fmt.Println("Клієнт підключився:", conn.RemoteAddr())

	defer func() {
		err := conn.Close()
		if err != nil {
			fmt.Println("Помилка закриття зʼєднання:", err)
			return
		}
		fmt.Println("Клієнт відключився:", conn.RemoteAddr())
	}()

	for {
		err := conn.SetReadDeadline(time.Now().Add(serverConnectionTimeout))
		if err != nil {
			fmt.Println("Помилка встановлення дедлайну:", err)
			return
		}

		request, errReceive := protocol.ReceiveMessage[protocol.Request](conn)
		if errReceive != nil {
			if errors.Is(errReceive, io.EOF) {
				return
			}
			if errors.Is(errReceive, os.ErrDeadlineExceeded) {
				fmt.Println("Клієнт відключений через неактивність:", conn.RemoteAddr())
				return
			}
			fmt.Println("Помилка отримання повідомлення:", errReceive)
			return
		}

		var response protocol.Response
		result, errCalculate := calculate(request.Expression)
		if errCalculate != nil {
			response.Error = errCalculate.Error()
		} else {
			response.Result = result
		}

		errSend := protocol.SendMessage(conn, response)
		if errSend != nil {
			fmt.Println("Помилка надсилання повідомлення:", errSend)
			return
		}
	}
}

func calculate(expression string) (float64, error) {
	program, errCompile := expr.Compile(expression, expr.AsFloat64())
	if errCompile != nil {
		return 0, fmt.Errorf("не вдалося скомпілювати вираз: %w", errCompile)
	}

	result, errRun := expr.Run(program, nil)
	if errRun != nil {
		return 0, fmt.Errorf("не вдалося обчислити вираз: %w", errRun)
	}

	floatResult, ok := result.(float64)
	if !ok {
		return 0, errors.New("результат не є числом")
	}

	if math.IsNaN(floatResult) || math.IsInf(floatResult, 0) {
		return 0, errors.New("невдалий результат обчислення (можливо ділення на нуль чи нечисловий результат)")
	}

	return floatResult, nil
}
