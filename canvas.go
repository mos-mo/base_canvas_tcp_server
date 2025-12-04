package main

import (
	"bytes"
	"encoding/binary"
	"sync"
)

type Canvas struct {
	mu      sync.RWMutex
	Strokes []*Stroke
}

type Stroke struct {
	ID     string
	Color  string
	Width  float64
	Points []Point
}

type Point struct {
	X float64
	Y float64
}

// 새로운 Canvas 생성
func NewCanvas() *Canvas {
	return &Canvas{
		Strokes: make([]*Stroke, 0),
		mu:      sync.RWMutex{},
	}
}

// Stroke 추가 (그리기 요청 처리 시 사용)
func (c *Canvas) AddStroke(s *Stroke) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.Strokes = append(c.Strokes, s)
}

// Stroke 하나 삭제
func (c *Canvas) DeleteStroke(id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, s := range c.Strokes {
		if s.ID == id {
			c.Strokes = append(c.Strokes[:i], c.Strokes[i+1:]...)
			return true // 삭제 성공
		}
	}
	return false // 해당 stroke 없음
}

// 전체 Stroke 삭제
func (c *Canvas) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.Strokes = c.Strokes[:0]
}

// 전체 Stroke 조회
func (c *Canvas) GetAll() []*Stroke {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// 외부에서 수정 못하게 깊은 복사까진 필요 없고, slice만 복사
	result := make([]*Stroke, len(c.Strokes))
	copy(result, c.Strokes)
	return result
}

// 전체 Stroke 조회 (byte slice로 반환)
func (c *Canvas) Bytes() []byte {
	c.mu.RLock()
	defer c.mu.RUnlock()

	buf := new(bytes.Buffer)

	// Stroke 개수
	binary.Write(buf, binary.BigEndian, uint16(len(c.Strokes)))

	for _, s := range c.Strokes {
		// Stroke ID
		binary.Write(buf, binary.BigEndian, uint16(len(s.ID)))
		buf.WriteString(s.ID)

		// Stroke Color
		binary.Write(buf, binary.BigEndian, uint16(len(s.Color)))
		buf.WriteString(s.Color)

		// Width(float64)
		binary.Write(buf, binary.BigEndian, s.Width)

		// Points 개수
		binary.Write(buf, binary.BigEndian, uint16(len(s.Points)))

		// Points 반복
		for _, p := range s.Points {
			binary.Write(buf, binary.BigEndian, p.X)
			binary.Write(buf, binary.BigEndian, p.Y)
		}
	}

	return buf.Bytes()
}

// Stroke 만들기 (클라이언트로부터 온 그리기 데이터 Byte로 Stroke 구조체 만들기)
func ParseStroke(data []byte) (*Stroke, error) {
	buf := bytes.NewReader(data)

	st := &Stroke{}

	// Stroke ID
	var idLen uint16
	if err := binary.Read(buf, binary.BigEndian, &idLen); err != nil {
		return nil, err
	}
	idBytes := make([]byte, idLen)
	if _, err := buf.Read(idBytes); err != nil {
		return nil, err
	}
	st.ID = string(idBytes)

	// Color
	var colorLen uint16
	if err := binary.Read(buf, binary.BigEndian, &colorLen); err != nil {
		return nil, err
	}
	colorBytes := make([]byte, colorLen)
	if _, err := buf.Read(colorBytes); err != nil {
		return nil, err
	}
	st.Color = string(colorBytes)

	// Width
	if err := binary.Read(buf, binary.BigEndian, &st.Width); err != nil {
		return nil, err
	}

	// Points Count
	var pointsCount uint16
	if err := binary.Read(buf, binary.BigEndian, &pointsCount); err != nil {
		return nil, err
	}

	// Points
	st.Points = make([]Point, pointsCount)
	for i := 0; i < int(pointsCount); i++ {
		if err := binary.Read(buf, binary.BigEndian, &st.Points[i].X); err != nil {
			return nil, err
		}
		if err := binary.Read(buf, binary.BigEndian, &st.Points[i].Y); err != nil {
			return nil, err
		}
	}

	return st, nil
}
