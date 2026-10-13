package user_test

import (
	"context"
	"testing"

	"github.com/anthes1s/suggestr/internal/database"
	"github.com/anthes1s/suggestr/internal/user"
	"github.com/anthes1s/suggestr/package/helper"
)

type User struct {
	ID    *string
	Name  string
	Email string
	Hash  string
}

type Movie struct {
	ID     *string
	TMDBID string
	IMDBID string
	Name   string
}

type SavedMovie struct {
	ID      *string
	MovieID string
	UserID  string
}

func TestUser(t *testing.T) {
	ctx := t.Context()

	infra := helper.InitInfra(ctx, t)

	router, err := user.New(infra.Server.RootGroup, infra.Database, infra.Cache)
	if err != nil {
		t.Fatalf("error occurred while initializing user module: %v", err)
	}

	t.Run("TestAddMovie", func(t *testing.T) {
		t.Run("should add a movie to users list", func(t *testing.T) {
			newUser, err := createUser(ctx, infra.Database, &User{
				Name:  "Filthy Frank",
				Email: "filthyfrank@gmail.com",
				Hash:  "idgaf",
			})
			if err != nil {
				t.Fatalf("failed to create a user: %v", err)
			}

			newMovie, err := createMovie(ctx, infra.Database, &Movie{
				TMDBID: "101",
				IMDBID: "tt101101",
				Name:   "Filthy Frank: Endgame",
			})
			if err != nil {
				t.Fatalf("failed to create a movie: %v", err)
			}

			if err = router.Service.AddMovie(ctx, *newUser.ID, *newMovie.ID); err != nil {
				t.Errorf("expected no error but got one: %v", err)
			}

			saved, err := getSavedMovie(ctx, infra.Database, &SavedMovie{
				UserID:  *newUser.ID,
				MovieID: *newMovie.ID,
			})
			if err != nil {
				t.Errorf("expected no error but got one: %v", err)
			}
			if saved.ID == nil {
				t.Errorf("expected an id of saved movie, but got nil")
			}
		})

		t.Run("should fail to save a movie", func(t *testing.T) {
			newUser, err := createUser(ctx, infra.Database, &User{
				Name:  "Filthy Franks Alter Ego",
				Email: "filthyfrankalterego@gmail.com",
				Hash:  "idgaf2",
			})
			if err != nil {
				t.Fatalf("failed to create a user: %v", err)
			}

			fakeID := "this-movie-doesnt-exist"
			invalidMovie := &Movie{
				ID: &fakeID,
			}

			if err := router.Service.AddMovie(ctx, *newUser.ID, *invalidMovie.ID); err == nil {
				t.Errorf("expected an error but got none")
			}
		})
	})

	t.Run("TestGetUserMovies", func(t *testing.T) {
		movies, users := seedDatabase(ctx, t, infra.Database)

		t.Run("should retrieve user movies", func(t *testing.T) {
			gotMovies, err := router.Service.GetMovies(ctx, *users[0].ID)
			if err != nil {
				t.Errorf("expected no error, but got one: %v", err)
			}

			wantMoviesIDs := []string{*movies[0].ID, *movies[2].ID, *movies[4].ID}

			if len(gotMovies) != len(wantMoviesIDs) {
				t.Errorf("got %v length, wanted %v instead", len(gotMovies), len(wantMoviesIDs))
			}
		})
	})
}

func createUser(ctx context.Context, db *database.Database, user *User) (*User, error) {
	query := `
		INSERT INTO users (name, email, hash) VALUES ($1, $2, $3) RETURNING id, name, email, hash
	`

	var gotUser User
	if err := db.Pool.QueryRow(ctx, query, user.Name, user.Email, user.Hash).Scan(&gotUser.ID, &gotUser.Name, &gotUser.Email, &gotUser.Hash); err != nil {
		return nil, err
	}

	return &gotUser, nil
}

func createMovie(ctx context.Context, db *database.Database, movie *Movie) (*Movie, error) {
	query := `
		INSERT INTO movie (tmdb_id, imdb_id, name) VALUES ($1, $2, $3) RETURNING id, tmdb_id, imdb_id, name
	`

	var gotMovie Movie
	if err := db.Pool.QueryRow(ctx, query, movie.TMDBID, movie.IMDBID, movie.Name).Scan(&gotMovie.ID, &gotMovie.TMDBID, &gotMovie.IMDBID, &gotMovie.Name); err != nil {
		return nil, err
	}

	return &gotMovie, nil
}

func getSavedMovie(ctx context.Context, db *database.Database, savedMovie *SavedMovie) (*SavedMovie, error) {
	query := `
		SELECT id, user_id, movie_id FROM user_movie WHERE user_id = $1 AND movie_id = $2
	`

	var gotSavedMovie SavedMovie
	if err := db.Pool.QueryRow(ctx, query, savedMovie.UserID, savedMovie.MovieID).Scan(&gotSavedMovie.ID, &gotSavedMovie.UserID, &gotSavedMovie.MovieID); err != nil {
		return nil, err
	}

	return &gotSavedMovie, nil
}

func saveMovie(ctx context.Context, db *database.Database, userID string, movieID string) error {
	query := `
		INSERT INTO user_movie (user_id, movie_id) VALUES ($1, $2)
	`

	if _, err := db.Pool.Exec(ctx, query, userID, movieID); err != nil {
		return err
	}

	return nil
}

func seedDatabase(ctx context.Context, t testing.TB, db *database.Database) ([]Movie, []User) {
	movies := []Movie{
		{TMDBID: "1", IMDBID: "1", Name: "Inception"},
		{TMDBID: "2", IMDBID: "2", Name: "Shawshank"},
		{TMDBID: "3", IMDBID: "3", Name: "Interstellar"},
		{TMDBID: "4", IMDBID: "4", Name: "Cyberpunk"},
		{TMDBID: "5", IMDBID: "5", Name: "Filthy Frank"},
	}
	for i, v := range movies {
		m, err := createMovie(ctx, db, &v)
		movies[i] = *m
		if err != nil {
			t.Fatalf("failed to seed a movie %v: %v", v, err)
		}
	}

	users := []User{
		{
			Name:  "John Doe",
			Email: "johndoe@gmail.com",
			Hash:  "johndoehash123",
		}, {
			Name:  "Anna Doe",
			Email: "annadoe@gmail.com",
			Hash:  "annadoehash123",
		},
	}
	for i, v := range users {
		u, err := createUser(ctx, db, &v)
		users[i] = *u
		if err != nil {
			t.Fatalf("failed to seed a user %v: %v", v, err)
		}
	}

	userSavedMoviePairs := []struct {
		UserID  *string
		MovieID *string
	}{
		{users[0].ID, movies[0].ID},
		{users[0].ID, movies[2].ID},
		{users[0].ID, movies[4].ID},
		{users[1].ID, movies[1].ID},
		{users[1].ID, movies[3].ID},
	}
	for _, v := range userSavedMoviePairs {
		if err := saveMovie(ctx, db, *v.UserID, *v.MovieID); err != nil {
			t.Fatalf("failed to seed saved movie %v for a user %v: %v", *v.MovieID, *v.UserID, err)
		}
	}

	return movies, users
}
