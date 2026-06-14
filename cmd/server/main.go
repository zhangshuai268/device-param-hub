package main

import (
	"device-param-hub/internal/handler"
	"device-param-hub/internal/model"
	"device-param-hub/internal/service"
	"device-param-hub/internal/websocket"
	"fmt"
	"log"
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func main() {
	// 初始化数据库
	db, err := model.InitDB(model.DefaultConfig())
	if err != nil {
		log.Fatalf("init db: %v", err)
	}

	// 初始化 WebSocket 管理器
	wsManager := websocket.NewManager()

	// 初始化 Service
	paramService := service.NewParamService(db, wsManager)

	// 初始化 Handler
	paramHandler := handler.NewParamHandler(paramService)
	deviceHandler := handler.NewDeviceHandler(wsManager)

	// 路由
	router := httprouter.New()

	// 设备 WebSocket 连接
	router.GET("/ws", deviceHandler.HandleWebSocket)

	// 设备管理
	router.GET("/api/devices", deviceHandler.ListDevices)

	// 参数管理
	router.GET("/api/params", paramHandler.ListParams)
	router.POST("/api/params", paramHandler.CreateParam)
	router.POST("/api/params/send", paramHandler.SendParam)

	// 静态页面
	router.ServeFiles("/static/*filepath", http.Dir("web"))

	addr := ":8080"
	fmt.Printf("Server starting on %s\n", addr)
	fmt.Println("Open http://localhost:8080/static/index.html")
	log.Fatal(http.ListenAndServe(addr, router))
}
