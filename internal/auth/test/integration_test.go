package auth_test

import (
	"testing"

	"github.com/anthes1s/suggestr/internal/auth"
)

func TestAuth(t *testing.T) {
	ctx := t.Context()

	infra := initInfra(ctx, t)

	router, err := auth.New(infra.Server.RootGroup, infra.Database, infra.Hasher, infra.Cache)
	if err != nil {
		t.Fatalf("error occurred while initializing auth module: %v", err)
	}

	t.Run("TestSignUp", func(t *testing.T) {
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

			got := res.Email
			want := userFound.Email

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
}
