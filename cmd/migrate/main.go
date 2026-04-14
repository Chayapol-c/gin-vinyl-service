package main

import (
	"flag"
	"gin-vinyl-service/database"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
)

func main() {
	command := flag.String("cmd", "up", "Migration command (up, down, reset, force)")
	version := flag.Int("version", 0, "Version to force (for force command)")
	flag.Parse()

	dbPath := os.Getenv("DATABASE_PATH")
	if dbPath == "" {
		dbPath = "album.db"
	}

	m, err := database.NewMigrator(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer m.Close()

	switch *command {
	case "up":
		err = m.Up()
	case "down":
		err = m.Down()
	case "reset":
		err = m.Drop()
	case "force":
		err = m.Force(*version)
	case "version":
		v, dirty, err := m.Version()
		if err != nil {
			log.Fatal(err)
		}
		log.Printf("Version: %d (dirty: %v)", v, dirty)
	default:
		log.Fatalf("Unknown command: %s", *command)
	}

	if err != nil && err != migrate.ErrNoChange {
		log.Fatal(err)
	}
	log.Printf("Migration '%s' completed successfully", *command)
}
