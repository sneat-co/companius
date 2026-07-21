package facade4companius

import (
	"context"
	"testing"

	"github.com/sneat-co/sneat-go-core/facade"
)

type mockUser struct {
	facade.UserContext
	userID string
}

func (m mockUser) GetUserID() string { return m.userID }

type mockContextWithUser struct {
	facade.ContextWithUser
	user facade.UserContext
}

func (m mockContextWithUser) User() facade.UserContext { return m.user }

func TestCreateCompany_MissingUserID(t *testing.T) {
	ctx := mockContextWithUser{
		ContextWithUser: facade.NewContextWithUserID(context.Background(), "base_user"),
		user:            mockUser{userID: ""},
	}
	_, err := CreateCompany(ctx, CreateCompanyRequest{})
	if err == nil || err.Error() != "user ID is missing" {
		t.Fatalf("expected missing user ID error, got %v", err)
	}
}
