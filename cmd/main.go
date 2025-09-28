package main

import (
	"fmt"
	"httpServer/conf"
	"httpServer/internal/server"
	"httpServer/internal/service"
	"log/slog"
)

func main() {
	config, err := conf.NewConfig("conf/httpConf.json")
	if err != nil {
		slog.Error("Failed to load config", slog.String("error", err.Error()))
		return
	}
	fmt.Println(config.Host, config.ServerPort)
	server := server.NewHTTPServer(config, service.NewDotChecker([]service.Dot{}))
	server.Start()
}