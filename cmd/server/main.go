package main

import (
	"log"
	"net/http"
	"os"

	"origin-service/internal/httpapi"
	"origin-service/internal/service"
)

func main() {
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	mux := http.NewServeMux()
	httpapi.NewHandler(service.New()).Register(mux)

	log.Printf("原产地判定服务启动，监听 %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("服务退出: %v", err)
	}
}
