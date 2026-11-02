package reviews_test

import (
	"context"
	"testing"

	"github.com/anthes1s/suggestr/internal/database"
	"github.com/anthes1s/suggestr/internal/reviews"
	"github.com/anthes1s/suggestr/package/helper"
)

type User struct {
	ID    string
	Name  string
	Email string
	Hash  string
}

type Movie struct {
	ID     string
	TMDBID string
	IMDBID string
	Name   string
}

type Review struct {
	ID      string
	UserID  string
	MovieID string
	Text    string
	Rating  int
}

func TestReview(t *testing.T) {
	ctx := t.Context()

	infra := helper.InitInfra(ctx, t)

	router, err := reviews.New(infra.Server.RootGroup, infra.Database, infra.Cache)
	if err != nil {
		t.Fatalf("error occurred while initializing reviews module: %v", err)
	}

	seededMovies, seededUsers := seedDatabase(ctx, t, infra.Database)

	t.Run("TestCreateReview", func(t *testing.T) {
		t.Run("should create a review", func(t *testing.T) {
			r := &Review{
				UserID:  seededUsers[0].ID,
				MovieID: seededMovies[0].ID,
				Text:    "i like it",
				Rating:  6,
			}

			review, err := router.Service.CreateReview(ctx, r.UserID, r.MovieID, r.Text, r.Rating)
			if err != nil {
				t.Errorf("expected no error, but got one: %v", err)
			}

			gotText := review.Text
			wantText := r.Text
			if gotText != wantText {
				t.Errorf("expected \"%s\" got \"%s\" instead", wantText, gotText)
			}

			gotRating := review.Rating
			wantRating := r.Rating
			if gotRating != wantRating {
				t.Errorf("expected %v got %v instead", wantRating, gotRating)
			}
		})

		t.Run("should fail to create second review for the same movie", func(t *testing.T) {
			r := &Review{
				UserID:  seededUsers[0].ID,
				MovieID: seededMovies[0].ID,
				Text:    "i like it",
				Rating:  6,
			}

			if _, err := router.Service.CreateReview(ctx, r.UserID, r.MovieID, r.Text, r.Rating); err == nil {
				t.Errorf("expected error, but got none")
			}
		})

		t.Run("should fail to create a review for non existing movie", func(t *testing.T) {
			r := &Review{
				UserID:  seededUsers[0].ID,
				MovieID: "fake-movie-id",
				Text:    "i like it",
				Rating:  6,
			}

			if _, err := router.Service.CreateReview(ctx, r.UserID, r.MovieID, r.Text, r.Rating); err == nil {
				t.Errorf("expected error, but got none")
			}
		})

		t.Run("should fail to create a review for non existing user", func(t *testing.T) {
			r := &Review{
				UserID:  "fake-user-id",
				MovieID: seededMovies[0].ID,
				Text:    "i like it",
				Rating:  6,
			}

			if _, err := router.Service.CreateReview(ctx, r.UserID, r.MovieID, r.Text, r.Rating); err == nil {
				t.Errorf("expected error, but got none")
			}
		})
	})

	t.Run("TestRemoveReview", func(t *testing.T) {
		t.Run("should remove existing review", func(t *testing.T) {
			r := &Review{
				UserID:  seededUsers[0].ID,
				MovieID: seededMovies[4].ID,
				Text:    "i hate it",
				Rating:  10,
			}

			want, err := createReview(ctx, infra.Database, r)
			if err != nil {
				t.Fatalf("failed to create review: %v", err)
			}

			got, err := router.Service.RemoveReview(ctx, r.UserID, r.MovieID)
			if err != nil {
				t.Errorf("expected no error but got one: %v", err)
			}

			if got.ID != want.ID || got.UserID != want.UserID || got.MovieID != want.MovieID {
				t.Errorf("unexpented error, invalid review removed")
			}
		})

		t.Run("should fail to remove non-existing review", func(t *testing.T) {
			r := &Review{
				UserID:  "fake-user-id",
				MovieID: "fake-movie-id",
			}

			_, err := router.Service.RemoveReview(ctx, r.UserID, r.MovieID)
			if err == nil {
				t.Errorf("expected error but got none")
			}
		})
	})

	t.Run("TestEditReview", func(t *testing.T) {
		t.Run("should edit a review", func(t *testing.T) {
			r := &Review{
				UserID:  seededUsers[0].ID,
				MovieID: seededMovies[1].ID,
				Text:    "love it",
				Rating:  10,
			}

			_, err := createReview(ctx, infra.Database, r)
			if err != nil {
				t.Fatalf("failed to create a review: %v", err)
			}

			wantText := "i h8 it"
			wantRating := 2

			got, err := router.Service.EditReview(ctx, r.UserID, r.MovieID, wantText, wantRating)
			if err != nil {
				t.Errorf("expected no error, but got one: %v", err)
			}

			if got.Text != wantText || got.Rating != wantRating {
				t.Errorf("failed to update a review\ntext: want %s, got %s\nrating: want %v, got %v", wantText, got.Text, wantRating, got.Rating)
			}
		})

		t.Run("should fail to edit a non-existing review", func(t *testing.T) {
			r := &Review{
				UserID:  "fake-user-id",
				MovieID: "fake-movie-id",
			}

			_, err := router.Service.EditReview(ctx, r.UserID, r.MovieID, "will error anyways", 2)
			if err == nil {
				t.Errorf("expected an error, but go none")
			}
		})

		t.Run("should fail to edit a review due to >10 rating", func(t *testing.T) {
			r := &Review{
				UserID:  seededUsers[0].ID,
				MovieID: seededMovies[1].ID,
				Text:    "love it",
				Rating:  999,
			}

			_, err := router.Service.EditReview(ctx, r.UserID, r.MovieID, r.Text, r.Rating)
			if err == nil {
				t.Errorf("expected an error, but got none")
			}
		})

		t.Run("should fail to edit a review due to <0 rating", func(t *testing.T) {
			r := &Review{
				UserID:  seededUsers[0].ID,
				MovieID: seededMovies[1].ID,
				Text:    "love it",
				Rating:  -999,
			}

			_, err := router.Service.EditReview(ctx, r.UserID, r.MovieID, r.Text, r.Rating)
			if err == nil {
				t.Errorf("expected an error, but got none")
			}
		})
	})
}

func createReview(ctx context.Context, db *database.Database, review *Review) (*Review, error) {
	query := `
		INSERT INTO review (user_id, movie_id, text, rating) VALUES ($1, $2, $3, $4) RETURNING id, user_id, movie_id, text, rating
	`

	var r Review
	if err := db.Pool.QueryRow(
		ctx, query, review.UserID, review.MovieID, review.Text, review.Rating,
	).Scan(
		&r.ID, &r.UserID, &r.MovieID, &r.Text, &r.Rating,
	); err != nil {
		return nil, err
	}

	return &r, nil
}

func createUser(ctx context.Context, db *database.Database, user *User) (*User, error) {
	query := `
		INSERT INTO users (name, email, hash) VALUES ($1, $2, $3) RETURNING id, name, email, hash
	`

	var gotUser User
	if err := db.Pool.QueryRow(
		ctx, query, user.Name, user.Email, user.Hash,
	).Scan(
		&gotUser.ID, &gotUser.Name, &gotUser.Email, &gotUser.Hash,
	); err != nil {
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

	return movies, users
}
