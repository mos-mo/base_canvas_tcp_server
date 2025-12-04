package main

import (
	"net"
)

// Client <-> Server가 통신할 때 사용하는 메시지의 구조체
type Message struct {
	Type    uint8  `json:"type"`
	Length  uint16 `json:"length"`
	Payload []byte `json:"payload"`
}

// Message 구조체를 Client에게 보낼 수 있는 형식의 바이트 배열로 변환하는 함수
func (m *Message) Bytes() []byte {
	buf := make([]byte, 3+len(m.Payload))
	buf[0] = m.Type
	buf[1] = byte(m.Length >> 8)   // 상위 8비트
	buf[2] = byte(m.Length & 0xFF) // 하위 8비트
	copy(buf[3:], m.Payload)
	return buf
}

// TCP 스트림에서 정확한 바이트 수를 읽는 함수
func readExact(conn net.Conn, buf []byte) error {
	total := 0
	size := len(buf)

	for total < size {
		n, err := conn.Read(buf[total:])
		if err != nil {
			return err
		}
		total += n
	}

	return nil
}
