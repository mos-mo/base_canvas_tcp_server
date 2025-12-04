package main

import (
	"log"
	"net"
)

// 클라이언트 첫 접속 이후에 성공 메시지를 보내주는 함수
func (s *Server) sendConnectMessage(conn net.Conn) error {
	msg := &Message{
		Type:    TypeConnectSuccess,
		Length:  0,
		Payload: nil,
	}

	buf := make([]byte, 3+len(msg.Payload))
	buf[0] = msg.Type
	buf[1] = byte(msg.Length >> 8)   // 상위 8비트
	buf[2] = byte(msg.Length & 0xFF) // 하위 8비트
	copy(buf[3:], msg.Payload)

	if _, err := conn.Write(buf); err != nil {
		return err
	}

	return nil
}

// 클라이언트 접속을 추가해주는 함수
func (s *Server) registerClient(id string, conn net.Conn) {
	log.Println("{client-register} ", id)

	s.mu.Lock()
	defer s.mu.Unlock()

	s.clients[id] = &Client{
		conn,
	}
}

// 클라이언트 접속을 해제해주는 함수
func (s *Server) unregisterClient(id string) {
	log.Println("{client-unregister} ", id)

	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.clients, id)
}
