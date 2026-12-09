package config

import (
	"context"
	"log"
	"os"
	"strings"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go/v4"
	"google.golang.org/api/option"
)

var FirestoreClient *firestore.Client
var FirebaseApp *firebase.App

func InitFirebase() {
	ctx := context.Background()

	// Path ke service account key
	var opt option.ClientOption

	if credJSON := os.Getenv("FIREBASE_CREDENTIALS_JSON"); credJSON != "" {
		opt = option.WithCredentialsJSON([]byte(credJSON))
	} else {
		serviceAccountPath := "./serviceAccountKey.json"
		if _, err := os.Stat(serviceAccountPath); os.IsNotExist(err) {
			log.Fatal("[ERROR] File serviceAccountKey.json tidak ditemukan dan FIREBASE_CREDENTIALS_JSON kosong!")
		}
		opt = option.WithCredentialsFile(serviceAccountPath)
	}

	projectID := strings.TrimSpace(os.Getenv("FIREBASE_PROJECT_ID"))
	if projectID == "" {
		projectID = "pendataan-pelanggan-65611"
	}
	config := &firebase.Config{
		ProjectID: projectID,
	}

	app, err := firebase.NewApp(ctx, config, opt)
	if err != nil {
		log.Fatalf("[ERROR] Gagal initialize Firebase: %v", err)
	}

	FirebaseApp = app

	// Initialize Firestore
	client, err := app.Firestore(ctx)
	if err != nil {
		log.Fatalf("[ERROR] Gagal initialize Firestore: %v", err)
	}

	FirestoreClient = client
	log.Println("[OK] Firebase Firestore berhasil terhubung!")
}
