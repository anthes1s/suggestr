package auth_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/anthes1s/suggestr/internal/auth"
	"github.com/anthes1s/suggestr/internal/database"
	"github.com/anthes1s/suggestr/package/cache"
	"github.com/anthes1s/suggestr/package/helper"
)

func TestAuth(t *testing.T) {
	ctx := t.Context()

	infra := helper.InitInfra(ctx, t)

	router, err := auth.New(infra.Server.RootGroup, infra.Database, infra.Hasher, infra.Cache)
	if err != nil {
		t.Fatalf("error occurred while initializing auth module: %v", err)
	}

	t.Run("TestSignUp", func(t *testing.T) {
		t.Run("should create new user (through gin.TestContext)", func(t *testing.T) {
		})

		t.Run("should create new user", func(t *testing.T) {
			argsNewUser := &auth.SignUpRequest{
				Name:     "new_testing_user",
				Email:    "new_testing_email@suggestr.com",
				Password: "new_testing_valid_pass",
			}

			res, err := router.Service.SignUp(ctx, argsNewUser)
			if err != nil {
				t.Fatalf("error occurred when calling a service: %v", err)
			}

			userFound := findUserByEmail(ctx, t, infra.Database, argsNewUser.Email)

			got := res.SID
			want, ok := sessionExists(ctx, t, infra.Cache, res.SID)
			if !ok {
				t.Fatalf("failed to get session id")
			}

			if got != want {
				t.Errorf("got %q want %q", got, want)
			}

			valid, err := infra.Hasher.Verify(userFound.Hash, argsNewUser.Password)
			if err != nil {
				t.Fatalf("error occurred when verifying hash: %v", err)
			}

			if !valid {
				t.Errorf("error occurred when verifycing hash: invalid hash")
			}
		})

		t.Run("should fail creating existing user", func(t *testing.T) {
			argsNewUser := &auth.SignUpRequest{
				Name:     "new_testing_user",
				Email:    "new_testing_email@suggestr.com",
				Password: "new_testing_valid_pass",
			}

			_, err := router.Service.SignUp(ctx, argsNewUser)

			if err == nil {
				t.Errorf("expected error but got none")
			}
		})
	})

	t.Run("TestSignIn", func(t *testing.T) {
		t.Run("should successfully log in an create a new valid session", func(t *testing.T) {
			argsExistingUser := &auth.SignInRequest{
				Email:    "new_testing_email@suggestr.com",
				Password: "new_testing_valid_pass",
			}

			res, err := router.Service.SignIn(ctx, argsExistingUser)
			if err != nil {
				t.Fatalf("sign in failed: %v", err)
			}

			user := findUserByEmail(ctx, t, infra.Database, argsExistingUser.Email)

			session := findSession(ctx, t, infra.Cache, res.SID)

			if session == nil {
				t.Errorf("failed to find session by id %v", res.SID)
			}

			if user.ID != session.UserID {
				t.Errorf("invalid session created: got %v want %v", user.ID, session.UserID)
			}
		})

		t.Run("should fail to log in", func(t *testing.T) {
			argsNonExistingUser := &auth.SignInRequest{
				Email:    "non_existing_email@suggestr.com",
				Password: "new_testing_valid_pass",
			}

			_, err := router.Service.SignIn(ctx, argsNonExistingUser)
			if err == nil {
				t.Errorf("expected error but got none")
			}
		})
	})

	t.Run("TestCheckUniqueEmail", func(t *testing.T) {
		t.Run("should return true", func(t *testing.T) {
			unique, err := router.Service.CheckUniqueEmail(ctx, "unique_email@suggestr.com")
			if err != nil {
				t.Fatalf("failed to check unique email")
			}

			got := unique
			want := true

			if got != want {
				t.Errorf("expected email to be unique")
			}
		})

		t.Run("should return false", func(t *testing.T) {
			unique, err := router.Service.CheckUniqueEmail(ctx, "new_testing_email@suggestr.com")
			if err != nil {
				t.Fatalf("failed to check unique email")
			}

			got := unique
			want := false

			if got != want {
				t.Errorf("expected email to be not unique")
			}
		})
	})
}

func findUserByEmail(ctx context.Context, t testing.TB, db *database.Database, email string) *auth.User {
	t.Helper()
	var user auth.User

	query := `
		SELECT created_at, updated_at, id, name, email, hash FROM users WHERE email = $1
	`

	if err := db.Pool.QueryRow(ctx, query, email).Scan(&user.CreatedAt, &user.UpdatedAt, &user.ID, &user.Name, &user.Email, &user.Hash); err != nil {
		t.Errorf("error occurred during scanning into a variable: %v", err)
	}

	return &user
}

func findSession(ctx context.Context, t testing.TB, c *cache.Cache, sid string) *cache.SessionMetadata {
	t.Helper()

	cmd := c.Client.Get(ctx, sid)

	b, err := cmd.Bytes()
	if err != nil {
		t.Fatalf("error occurred while extracting bytes from valkey cmd: %v", err)
	}

	var meta cache.SessionMetadata
	if err := json.Unmarshal(b, &meta); err != nil {
		t.Fatalf("error occurred while unmarshaling json: %v", err)
	}

	return &meta
}

func sessionExists(ctx context.Context, t testing.TB, c *cache.Cache, sid string) (string, bool) {
	t.Helper()

	cmd := c.Client.Get(ctx, sid)

	_, err := cmd.Bytes()
	if err != nil {
		t.Fatalf("error occurred while extracting bytes from valkey cmd: %v", err)
		return "", false
	}

	return sid, true
}
