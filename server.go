package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"sync"
)

// 클라이언트 구조체
type Client struct {
	conn net.Conn
}

// 서버 구조체
type Server struct {
	ln      net.Listener
	clients map[string]*Client
	mu      sync.RWMutex

	canvas *Canvas
}

// 서버 생성 함수
func CreateServer() (*Server, error) {
	ln, err := net.Listen("tcp", ":6996")
	if err != nil {
		return nil, err
	}

	return &Server{
		ln:      ln,
		clients: make(map[string]*Client),
		mu:      sync.RWMutex{},

		canvas: NewCanvas(),
	}, nil
}

// 지속적으로 접속을 받아주는 함수
func (s *Server) handleAcceptClients() {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			log.Println("{client-accept}: ", err.Error())
			continue
		}

		go s.handleConnectClient(conn)
	}
}

// 클라이언트 접속 관리 함수
func (s *Server) handleConnectClient(conn net.Conn) {
	id := conn.RemoteAddr().String()

	defer func() {
		conn.Close()
		s.unregisterClient(id)
	}()

	s.registerClient(id, conn)
	if err := s.sendConnectMessage(conn); err != nil {
		log.Println("{error}: 클라이언트 접속 메시지 전송 실패")
		return
	}

	for {
		// Header (3 bytes) 받기
		header := make([]byte, 3)
		if err := readExact(conn, header); err != nil {
			if err == io.EOF {
				return
			}
			log.Println("{error}: 메시지 헤더 읽기 실패:", err)
			return
		}

		msgType := header[0]
		length := int(header[1])<<8 | int(header[2])

		// Payload 받기 / 데이터 읽기
		payload := make([]byte, length)
		if length > 0 {
			if err := readExact(conn, payload); err != nil {
				log.Println("{error}: 메시지 페이로드 읽기 실패:", err)
				return
			}
		}

		// Message 객체 생성
		msg := &Message{
			Type:    msgType,
			Length:  uint16(length),
			Payload: payload,
		}

		fmt.Println(msg)
		s.handleClientMessage(msg, id)
	}
	return
}

// 클라이언트로 받은 메시지를 Type에 맞게 관리해주는 함수
func (s *Server) handleClientMessage(msg *Message, clientID string) {
	switch msg.Type {
	case TypePing:
		s.receivePingMessage(clientID)
	case TypeCanvasGetAll:
		s.receiveCanvasGetAllMessage(clientID)
	case TypeCanvasDrawRequest:
		stroke, err := ParseStroke(msg.Payload)
		if err != nil {
			log.Println("{error-canvas-draw}: 스타일 파싱 실패:", err)
			return
		}
		s.canvas.AddStroke(stroke)
		s.broadcastCanvas()
	default:
		log.Println("{error}: 메시지 타입 처리 실패")
	}
	return
}
