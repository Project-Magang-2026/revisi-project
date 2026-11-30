package config

import (
	"context"
	"log"
	"os"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go/v4"
	"google.golang.org/api/option"
)

var FirestoreClient *firestore.Client

func InitFirebase() {
	ctx := context.Background()

	// Path ke service account key
	serviceAccountPath := "./serviceAccountKey.json"

	// Cek apakah file ada
	if _, err := os.Stat(serviceAccountPath); os.IsNotExist(err) {
		log.Fatal("[ERROR] File serviceAccountKey.json tidak ditemukan di folder project!")
	}

	// Initialize Firebase App
	opt := option.WithCredentialsFile(serviceAccountPath)

	config := &firebase.Config{
		ProjectID: "pendataan-pelanggan-65611", // GANTI DENGAN PROJECT ID ANDA!
	}

	app, err := firebase.NewApp(ctx, config, opt)
	if err != nil {
		log.Fatalf("[ERROR] Gagal initialize Firebase: %v", err)
	}

	// Initialize Firestore
	client, err := app.Firestore(ctx)
	if err != nil {
		log.Fatalf("[ERROR] Gagal initialize Firestore: %v", err)
	}

	FirestoreClient = client
	log.Println("[OK] Firebase Firestore berhasil terhubung!")
}
