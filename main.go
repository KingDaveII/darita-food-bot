package main

import (
	"context"
	"flag"
	"log"
	"os"
	"path/filepath"

	tgClient "github.com/KingDaveII/darita-food-bot/clients/telegram"
	eventconsumer "github.com/KingDaveII/darita-food-bot/consumer/event-consumer"
	"github.com/KingDaveII/darita-food-bot/events/telegram"
	"github.com/KingDaveII/darita-food-bot/storage/sqlite"
)

const (
	tgBotHost = "api.telegram.org"
	// storagePath = "storage"
	sqliteStoragePath = "data/sqlite/storage.db"
	batchSize         = 100
)

func main() {
	// s := files.New(storagePath)
	token, path := parseFlags()
	abs, _ := filepath.Abs(path)
	log.Printf("opening sqlite at %s", abs)
	s, err := sqlite.New(abs)
	if err != nil {
		log.Fatal("failed to create SQLite storage: ", err)
	}

	// TODO: Add a proper context with timeout or cancellation handling
	err = s.Init(context.TODO())
	if err != nil {
		log.Fatal("failed to initialize SQLite storage: ", err)
	}

	eventsProcessor := telegram.New(
		tgClient.New(tgBotHost, token),
		s)

	log.Print("service started")

	consumer := eventconsumer.New(eventsProcessor, eventsProcessor, batchSize)

	if err := consumer.Start(); err != nil {
		log.Fatal("service is stopped: ", err)
	}

}

/*
*
func mustToken() string {

		//	token := flag.String(
		//		"tg-bot-token",
		//		"",
		//		"token for accessing the Telegram Bot API",
		//	)
		//	flag.Parse()

		token := flag.String("tg-bot-token",
			getEnvVar("TG_BOT_TOKEN", ""),
			"token for accessing the Telegram Bot API")
		flag.Parse()
		if *token == "" {
			log.Fatal("token is not specified")
		}
		return *token
	}

	func canStoragePath() string {
		path := flag.String(
			"DB_PATH",
			"",
			"path to the storage directory",
		)
		flag.Parse()

		log.Printf("storage path: %s", *path)

		if *path == "" {
			return sqliteStoragePath
		}
		return *path
	}
*/
func parseFlags() (string, string) {
	token := flag.String("tg-bot-token",
		getEnvVar("TG_BOT_TOKEN", ""),
		"token for accessing the Telegram Bot API")

	path := flag.String("DB_PATH",
		getEnvVar("DB_PATH", sqliteStoragePath),
		"path to the storage directory")

	// Need the token to be specified, otherwise the bot cannot function
	if *token == "" {
		log.Fatal("token is not specified")
	}

	flag.Parse()
	return *token, *path
}

func getEnvVar(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		log.Printf("using %s from environment variable: %s", key, value)
		return value
	}
	log.Printf("environment variable %s is not set, using default value: %s", key, defaultValue)
	return defaultValue
}
