package main

import "log"

// 클라이언트로부터 받은 PING 메시지를 별도처리해주는 함수
func (s *Server) receivePingMessage(clientID string) error {
	msg := &Message{
		Type:    TypePong,
		Length:  0,
		Payload: nil,
	}

	buf := msg.Bytes()

	s.mu.RLock()
	defer s.mu.RUnlock()

	client := s.clients[clientID]
	if _, err := client.conn.Write(buf); err != nil {
		return err
	}

	return nil
}

// 클라이언트로부터 받은 이외의 모든 메시지를 처리해주는 함수
func (s *Server) receiveCanvasGetAllMessage(clientID string) error {
	// Canvas 데이터를 직렬화
	canvasBuf := s.canvas.Bytes()

	msg := &Message{
		Type:    TypeCanvasGetAllResponse,
		Length:  uint16(len(canvasBuf)),
		Payload: canvasBuf,
	}

	s.mu.RLock()
	client := s.clients[clientID]
	s.mu.RUnlock()

	_, err := client.conn.Write(msg.Bytes())
	return err
}

// 클라이언트에게 Canvas 데이터 전송
func (s *Server) broadcastCanvas() {
	s.mu.RLock()
	defer s.mu.RUnlock()

	canvasBytes := s.canvas.Bytes()
	msg := &Message{
		Type:    TypeCanvasGetAllResponse,
		Length:  uint16(len(canvasBytes)),
		Payload: canvasBytes,
	}
	messageBytes := msg.Bytes()

	for id, client := range s.clients {
		if _, err := client.conn.Write(messageBytes); err != nil {
			log.Println("{error-broadcase-canvas-response} ", id, err.Error())
		}
	}
	return
}
