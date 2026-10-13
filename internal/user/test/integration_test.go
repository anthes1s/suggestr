package user_test

import (
	"testing"

	"github.com/anthes1s/suggestr/internal/user"
	"github.com/anthes1s/suggestr/package/helper"
)

func TestUser(t *testing.T) {
	ctx := t.Context()

	infra := helper.InitInfra(ctx, t)

	_, err := user.New(infra.Server.RootGroup, infra.Database, infra.Cache)
	if err != nil {
		t.Fatalf("error occurred while initializing user module: %v", err)
	}

	t.Run("TestAddMovie", func(t *testing.T) {})
}
