package services

import (
	"context"
	"log"
	"regexp"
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

// GetTechnicianTopics menghasilkan daftar topic FCM dari string comma-separated
// berisi nama teknisi individual.
// Contoh: "Budi Santoso, Candra Wijaya" -> ["tech-budi-santoso", "tech-candra-wijaya"]
// Logika slugify disamakan persis dengan Flutter di fcm_service.dart (_slugifyTechnicianName).
func GetTechnicianTopics(assignedTechnician string) []string {
	trimmed := strings.TrimSpace(assignedTechnician)
	if trimmed == "" {
		return []string{"role-technician"}
	}

	parts := strings.Split(trimmed, ",")
	topicSet := make(map[string]bool)
	re := regexp.MustCompile(`[^a-z0-9]+`)

	for _, part := range parts {
		name := strings.ToLower(strings.TrimSpace(part))
		if name == "" {
			continue
		}

		// Slugify: ganti semua karakter non-alphanumeric dengan dash
		slug := re.ReplaceAllString(name, "-")
		// Hapus dash di awal dan akhir
		slug = strings.Trim(slug, "-")
		if slug == "" {
			continue
		}
		// Batasi panjang topic FCM maksimal 48 karakter
		if len(slug) > 48 {
			slug = slug[:48]
			slug = strings.TrimRight(slug, "-")
		}

		topicSet["tech-"+slug] = true
	}

	if len(topicSet) == 0 {
		return []string{"role-technician"}
	}

	topics := make([]string, 0, len(topicSet))
	for t := range topicSet {
		topics = append(topics, t)
	}
	return topics
}
