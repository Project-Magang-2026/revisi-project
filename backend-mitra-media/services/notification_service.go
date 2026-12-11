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

// SendToTopic mengirim notifikasi FCM ke topic tertentu dengan mekanisme retry.
// Menggunakan goroutine agar tidak memblokir HTTP request, tetapi dengan retry
// dan logging yang memadai untuk debugging.
func (s *NotificationService) SendToTopic(topic, title, body string, data map[string]string) {
	go func() {
		const maxRetries = 3
		const retryDelay = 2 * time.Second

		for attempt := 1; attempt <= maxRetries; attempt++ {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)

			client, err := config.FirebaseApp.Messaging(ctx)
			if err != nil {
				log.Printf("[ERROR] FCM Client init (attempt %d/%d, topic=%s): %v",
					attempt, maxRetries, topic, err)
				cancel()
				if attempt < maxRetries {
					time.Sleep(retryDelay)
					continue
				}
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
			cancel()

			if err != nil {
				log.Printf("[ERROR] FCM Send (attempt %d/%d, topic=%s): %v",
					attempt, maxRetries, topic, err)
				if attempt < maxRetries {
					time.Sleep(retryDelay)
					continue
				}
				log.Printf("[FATAL] FCM failed after %d attempts to topic %s",
					maxRetries, topic)
				return
			}

			log.Printf("[OK] FCM Sent to %s (attempt %d): %s",
				topic, attempt, response)
			return
		}
	}()
}

// GetTechnicianTopics menghasilkan daftar topic FCM dari string comma-separated
// berisi nama teknisi individual.
// Contoh: "Budi Santoso, Candra" → ["tech-budi-santoso", "tech-candra"]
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

		slug := re.ReplaceAllString(name, "-")
		slug = strings.Trim(slug, "-")
		if slug == "" {
			continue
		}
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
