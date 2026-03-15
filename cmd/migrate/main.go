package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"path/filepath"

	"folderstructure-go/internal/config"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	command := flag.String("command", "up", "Migration command: up, down, down-all, version, force")
	steps := flag.Int("steps", 1, "Number of steps for down command")
	forceVersion := flag.Int("version", 0, "Version to force for force command")
	path := flag.String("path", "internal/database/postgres/migrations", "Path to migration files")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	if cfg.Database.Driver != config.DBDriverPostgres {
		log.Fatalf("migrations require DB_DRIVER=postgres, current=%s", cfg.Database.Driver)
	}

	absPath, err := filepath.Abs(*path)
	if err != nil {
		log.Fatalf("resolve migrations path: %v", err)
	}

	m, err := migrate.New("file://"+absPath, cfg.Postgres.DSN)
	if err != nil {
		log.Fatalf("create migrator: %v", err)
	}
	defer func() {
		srcErr, dbErr := m.Close()
		if srcErr != nil {
			log.Printf("close migration source: %v", srcErr)
		}
		if dbErr != nil {
			log.Printf("close migration db: %v", dbErr)
		}
	}()

	switch *command {
	case "up":
		err = m.Up()
	case "down":
		err = m.Steps(-*steps)
	case "down-all":
		err = m.Down()
	case "version":
		version, dirty, versionErr := m.Version()
		if versionErr != nil {
			if errors.Is(versionErr, migrate.ErrNilVersion) {
				fmt.Println("version: none (no migrations applied)")
				return
			}
			log.Fatalf("get version: %v", versionErr)
		}
		fmt.Printf("version: %d dirty: %v\n", version, dirty)
		return
	case "force":
		if *forceVersion <= 0 {
			log.Fatal("-version must be > 0 for force command")
		}
		err = m.Force(*forceVersion)
	default:
		log.Fatalf("unknown command: %s", *command)
	}

	if err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			fmt.Println("no change")
			return
		}
		log.Fatalf("migration %s failed: %v", *command, err)
	}

	fmt.Printf("migration %s completed successfully\n", *command)
}
