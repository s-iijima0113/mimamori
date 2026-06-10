package main

import (
	"database/sql"
	"io/fs"
	"log"
	"os"
	"sort"

	_ "github.com/lib/pq"

	mimamoridb "github.com/s-iijima0113/mimamori/db"
)

func main() {
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal("failed to open db:", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatal("failed to connect to database:", err)
	}

	entries, err := fs.ReadDir(mimamoridb.MigrationFiles, "migrations")
	if err != nil {
		log.Fatal("failed to read migrations:", err)
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		data, err := fs.ReadFile(mimamoridb.MigrationFiles, "migrations/"+entry.Name())
		if err != nil {
			log.Fatalf("failed to read %s: %v", entry.Name(), err)
		}
		if _, err := db.Exec(string(data)); err != nil {
			log.Fatalf("migration %s failed: %v", entry.Name(), err)
		}
		log.Printf("applied: %s", entry.Name())
	}

	log.Println("migrations complete")
}
