package main

// Message 구조체의 메시지 타입
const (
	TypePing           uint8 = iota // 클라이언트로부터 받은 PING 요청
	TypePong                        // 클라이언트로부터 받은 PONG 응답
	TypeConnectSuccess              // 클라이언트 연결 성공시에

	TypeCanvasGetAll         // 클라이언트에게 최초 Canvas 전체 요청
	TypeCanvasGetAllResponse // 클라이언트에게 Canvas 전체 응답

	TypeCanvasDrawRequest      // 클라이언트로부터 Canvas 그리기 요청
	TypeCanvasDeleteRequest    // 클라이언트로부터 Canvas 지우기 요청
	TypeCanvasDeleteAllRequest // 클라이언트로부터 Canvas 전체 지우기 요청
)
