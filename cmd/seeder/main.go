package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"time"

	"github.com/anthes1s/suggestr/internal/database"
	"github.com/anthes1s/suggestr/package/tmdb"
)

const (
	sqlCreateRaw = "INSERT INTO movie_raw (tmdb_id, imdb_id, raw) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING;"
)

func main() {
	seedType := flag.String("type", "seq", "seeder type")
	dailyExportPath := flag.String("daily_export_path", "/app/movies.json", `if "file" seed type is used, you are also required to pass a daily export path`)

	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	db, err := database.New(ctx, &database.Config{
		URL: os.Getenv("DATABASE_URL"),
	})
	if err != nil {
		log.Fatalf(`failed to initialize a database: %v`, err)
	}

	tmdbClient, err := tmdb.New(nil)
	if err != nil {
		log.Fatalf(`failed to initialize a tmdb client: %v`, err)
	}

	switch *seedType {
	case `file`:
		{
			if dailyExportPath == nil || *dailyExportPath == "" {
				log.Fatalf(`"daily_export_path" is missing. "daily_export_path" flag is required for "file" seeder`)
			}

			err := FileSeed(context.Background(), db, tmdbClient, *dailyExportPath)
			if err != nil {
				log.Fatalf(`"%v" seeder failed: %v`, *seedType, err)
			}
		}
	case `pop`:
		{
			err := PopSeed(context.Background(), db, tmdbClient)
			if err != nil {
				log.Fatalf(`"%v" seeder failed: %v`, *seedType, err)
			}
		}
	case `seq`:
		{
			err := SeqSeed(ctx, db, tmdbClient)
			if err != nil {
				log.Fatalf(`"%v" seeder failed: %v`, *seedType, err)
			}
		}
	default:
		log.Fatalf(`seeder type of %v is unsupported, use %v/%v/%v`, *seedType, `file`, `seq`, `pop`)
	}
}

type idExportLine struct {
	ID         int     `json:"id"`
	Popularity float64 `json:"popularity"`
	Adult      bool    `json:"adult"`
}

func FileSeed(ctx context.Context, db *database.Database, tmdb *tmdb.TMDB, path string) error {
	ids, err := loadIDs(path)
	if err != nil {
		return fmt.Errorf("load ids: %w", err)
	}

	log.Printf("loaded %d ids from %s", len(ids), path)

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	var seeded, failed int

	for i, id := range ids {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}

		idStr := strconv.Itoa(id)

		movie, err := tmdb.GetMovie(ctx, idStr)
		if err != nil {
			log.Printf("seeding %s (%d/%d): get movie: %v", idStr, i+1, len(ids), err)
			failed++
			continue
		}

		if err := createRaw(ctx, db, movie); err != nil {
			log.Printf("seeding %s (%d/%d): create raw: %v", idStr, i+1, len(ids), err)
			failed++
			continue
		}

		seeded++
		log.Printf("seeded %s (%d/%d)", idStr, i+1, len(ids))
	}

	log.Printf("done: seeded %d, failed %d", seeded, failed)

	return nil
}

func PopSeed(ctx context.Context, db *database.Database, tmdb *tmdb.TMDB) error {
	currentPage := 1
	maxPage := 1

	for currentPage <= maxPage {
		res, err := tmdb.GetPopularMoviesIDs(ctx, currentPage)
		if err != nil {
			return err
		}

		log.Printf("current page: %v, max pages: %v", currentPage, maxPage)

		for _, id := range res.IDs {
			mov, err := tmdb.GetMovie(ctx, id)
			if err != nil {
				return err
			}
			log.Printf("seeding movie, id: %s", id)

			if err := createRaw(ctx, db, mov); err != nil {
				return err
			}
		}

		currentPage = res.CurrentPage + 1
		maxPage = res.MaxPages
	}

	return nil
}

func SeqSeed(ctx context.Context, db *database.Database, tmdb *tmdb.TMDB) error {
	offset, err := calculateOffset(ctx, db)
	if err != nil {
		return fmt.Errorf("calculate offset: %w", err)
	}

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for id := offset + 1; ; id++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}

		idStr := strconv.Itoa(id)

		movie, err := tmdb.GetMovie(ctx, idStr)
		if err != nil {
			log.Printf("seeding %s: get movie: %v", idStr, err)
			continue
		}

		if err := createRaw(ctx, db, movie); err != nil {
			log.Printf("seeding %s: create raw: %v", idStr, err)
			continue
		}

		log.Printf("seeded %s", idStr)
	}
}

func calculateOffset(ctx context.Context, db *database.Database) (int, error) {
	var offset int
	query := `SELECT COALESCE(MAX(tmdb_id::int), 0) FROM movie_raw`

	if err := db.Pool.QueryRow(ctx, query).Scan(&offset); err != nil {
		return 0, err
	}

	return offset, nil
}

func createRaw(ctx context.Context, db *database.Database, movie *tmdb.RawPayload) error {
	if _, err := db.Pool.Exec(ctx, sqlCreateRaw, strconv.Itoa(movie.TMDBID), movie.IMDBID, movie.Raw); err != nil {
		return err
	}

	return nil
}

func loadIDs(path string) ([]int, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open ids file: %w", err)
	}
	defer f.Close()

	var entries []idExportLine

	scanner := bufio.NewScanner(f)

	for lineNum := 1; scanner.Scan(); lineNum++ {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var entry idExportLine
		if err := json.Unmarshal(line, &entry); err != nil {
			return nil, fmt.Errorf("line %d: parse: %w", lineNum, err)
		}

		if entry.Adult {
			continue
		}

		entries = append(entries, entry)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read ids file: %w", err)
	}

	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].Popularity > entries[j].Popularity
	})

	ids := make([]int, len(entries))
	for i, e := range entries {
		ids[i] = e.ID
	}

	return ids, nil
}
