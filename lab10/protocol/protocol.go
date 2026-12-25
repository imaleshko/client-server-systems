package protocol

import (
	"encoding/binary"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
)

const maxMessageSize = math.MaxUint16

type Request struct {
	Expression string `json:"expression"`
}

type Response struct {
	Result float64 `json:"result"`
	Error  string  `json:"error,omitempty"`
}

type messageTypes interface {
	Request | Response
}

func SendMessage[T messageTypes](conn net.Conn, data T) error {
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("не вдалося маршалізувати: %w", err)
	}

	messageLength := len(jsonBytes)
	if messageLength > maxMessageSize {
		return fmt.Errorf("повідомлення надто велике: %d байтів", messageLength)
	}

	message := make([]byte, 2+messageLength)
	binary.BigEndian.PutUint16(message[:2], uint16(messageLength))
	copy(message[2:], jsonBytes)

	_, err = conn.Write(message)
	if err != nil {
		return fmt.Errorf("не вдалося надіслати повідомлення: %w", err)
	}

	return nil
}

func ReceiveMessage[T messageTypes](conn net.Conn) (T, error) {
	var emptyMessage T

	messageLengthData := make([]byte, 2)
	_, err := io.ReadFull(conn, messageLengthData)
	if err != nil {
		return emptyMessage, fmt.Errorf("не вдалося прочитати довжину повідомлення: %w", err)
	}

	messageLength := binary.BigEndian.Uint16(messageLengthData)
	if messageLength == 0 {
		return emptyMessage, errors.New("отримано порожнє повідомлення")
	}

	messageBytes := make([]byte, messageLength)
	_, err = io.ReadFull(conn, messageBytes)
	if err != nil {
		return emptyMessage, fmt.Errorf("не вдалося прочитати повідомлення: %w", err)
	}

	var message T
	err = json.Unmarshal(messageBytes, &message)
	if err != nil {
		return emptyMessage, fmt.Errorf("не вдалося демаршалізувати: %w", err)
	}

	return message, nil
}
