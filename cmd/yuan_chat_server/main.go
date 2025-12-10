package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"yuan_chat/internal/config"
	"yuan_chat/internal/server"
	"yuan_chat/internal/service/chat"
	"yuan_chat/internal/service/kafka"
	"yuan_chat/internal/service/redis"
	"yuan_chat/pkg/zlog"
)

func main() {
	config := config.GetConfig()
	host := config.MainConfig.Host
	port := config.MainConfig.Port

	kafkaConfig := config.KafkaConfig
	if kafkaConfig.MessageMode == "kafka" {
		kafka.KafkaService.KafkaInit()
	}
	if kafkaConfig.MessageMode == "channel" {
		go chat.ChatServer.Start()
	} else {
		go chat.KafkaChatServer.Start()
	}

	go func() {
		addr := fmt.Sprintf("%s:%d", host, port)
		zlog.Info("Yuan Chat Server is running at " + addr)

		// If TLS cert or key files are missing, fall back to plain HTTP for local development.
		if _, err := os.Stat(config.MainConfig.CertFile); os.IsNotExist(err) {
			zlog.Info("TLS cert file not found; starting HTTP server for local testing")
			if err := server.GE.Run(addr); err != nil {
				zlog.Fatal("Failed to start Yuan Chat Server: " + err.Error())
			}
			return
		}
		if _, err := os.Stat(config.MainConfig.KeyFile); os.IsNotExist(err) {
			zlog.Info("TLS key file not found; starting HTTP server for local testing")
			if err := server.GE.Run(addr); err != nil {
				zlog.Fatal("Failed to start Yuan Chat Server: " + err.Error())
			}
			return
		}

		if err := server.GE.RunTLS(
			addr,
			config.MainConfig.CertFile,
			config.MainConfig.KeyFile,
		); err != nil {
			zlog.Fatal("Failed to start Yuan Chat Server: " + err.Error())
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	zlog.Info("Yuan Chat Server is shutting down...")

	if kafkaConfig.MessageMode == "kafka" {
		chat.KafkaChatServer.Close()
	}

	chat.ChatServer.Close()

	if err := redis.DeleteAllKeys(); err != nil {
		zlog.Error(err.Error())
	} else {
		zlog.Info("All Redis keys deleted successfully.")
	}

	zlog.Info("Yuan Chat Server has exited.")
}
