package main

import (
	"log"

	"git.magicany.cc/black1552/gf-common/server/ws"
	"git.magicany.cc/black1552/gf-common/tcp"
)

func main() {
	// 测试WebSocket
	log.Println("开始测试WebSocket...")
	ws.TestWebSocket()
	log.Println("WebSocket测试完成")

	// 测试TCP
	log.Println("开始测试TCP...")
	tcp.TestTCP()
	log.Println("TCP测试完成")

	log.Println("所有测试完成")
}
