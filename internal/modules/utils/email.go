package utils

import (
	"context"
	"trading-bot/internal/client/publisher"
	"trading-bot/logger"

	"go.uber.org/zap"
)

const (
	HTML = "html"
	TEXT = "text"
)

type NotificationEvent struct {
	To        string `json:"to"`
	Subject   string `json:"subject"`
	Body      string `json:"body"`
	EmailType string `json:"emailType"`
}

func SendEvent(event *NotificationEvent) {
	client := publisher.GetPublisher([]string{"localhost:9092"})
	defer client.Close()

	err := client.Publish(context.Background(), "notifications", "", event)
	if err != nil {
		logger.Log.Error("Error publishing event", zap.Error(err))
	}
}
