package main

func main() {
	server, err := CreateServer()
	if err != nil {
		panic("{error}: 서버 생성 실패")
	}
	defer server.ln.Close()
	go server.handleAcceptClients()

	select {}
}
