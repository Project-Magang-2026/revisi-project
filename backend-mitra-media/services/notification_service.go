package services

import (
	"context"
	"log"
	"strings"
	"time"

	"backend-mitra-media/config"

	"firebase.google.com/go/v4/messaging"
)

type NotificationService struct{}

func NewNotificationService() *NotificationService {
	return &NotificationService{}
}

// SendToTopic mengirim notifikasi ke FCM Topic
func (s *NotificationService) SendToTopic(topic, title, body string, data map[string]string) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		client, err := config.FirebaseApp.Messaging(ctx)
		if err != nil {
			log.Printf("[ERROR] FCM Client init: %v", err)
			return
		}

		message := &messaging.Message{
			Notification: &messaging.Notification{
				Title: title,
				Body:  body,
			},
			Data:  data,
			Topic: topic,
		}

		response, err := client.Send(ctx, message)
		if err != nil {
			log.Printf("[ERROR] FCM Send to %s: %v", topic, err)
		} else {
			log.Printf("[OK] FCM Sent to %s: %s", topic, response)
		}
	}()
}

// GetTeamTopic memetakan nama tim teknisi ke topic FCM yang valid
func GetTeamTopic(teamName string) string {
	lower := strings.ToLower(teamName)
	if strings.Contains(lower, "alpha") {
		return "team-alpha"
	}
	if strings.Contains(lower, "beta") {
		return "team-beta"
	}
	if strings.Contains(lower, "gamma") {
		return "team-gamma"
	}
	return "role-technician" // fallback
}
