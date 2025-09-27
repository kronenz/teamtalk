package main

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var clients = make(map[*websocket.Conn]bool) // 연결된 클라이언트를 저장하는 맵
var broadcast = make(chan Message)           // 메시지 브로드캐스트 채널

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // 모든 오리진에서의 연결을 허용
	},
}

// 메시지 구조체
type Message struct {
	Username string `json:"username"`
	Message  string `json:"message"`
}

func handleConnections(w http.ResponseWriter, r *http.Request) {
	// HTTP 연결을 웹소켓으로 업그레이드
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer ws.Close()

	// 새로운 클라이언트 등록
	clients[ws] = true

	for {
		var msg Message
		// 새로운 메시지를 JSON 형태로 읽어옴
		err := ws.ReadJSON(&msg)
		if err != nil {
			log.Printf("error: %v", err)
			delete(clients, ws)
			break
		}
		// 읽어온 메시지를 브로드캐스트 채널로 전송
		broadcast <- msg
	}
}

func handleMessages() {
	for {
		// 브로드캐스트 채널에서 메시지를 가져옴
		msg := <-broadcast
		// 연결된 모든 클라이언트에게 메시지를 전송
		for client := range clients {
			err := client.WriteJSON(msg)
			if err != nil {
				log.Printf("error: %v", err)
				client.Close()
				delete(clients, client)
			}
		}
	}
}

func main() {
	// 파일 서버 설정 (프론트엔드 파일을 제공하기 위함)
	fs := http.FileServer(http.Dir("../client/build"))
	http.Handle("/", fs)

	// 웹소켓 라우트 설정
	http.HandleFunc("/ws", handleConnections)

	// 메시지 핸들러를 고루틴으로 실행
	go handleMessages()

	log.Println("http server started on :8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("ListenAndServe: ", err)
	}
}