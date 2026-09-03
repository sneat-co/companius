package facade4companius

import (
	"context"
	"fmt"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/sneat-core-modules/userus/dbo4userus"
	"github.com/sneat-co/sneat-go-core/facade"
)

// CreateCompanyRequest holds data for company creation.
type CreateCompanyRequest struct {
	Type  string `json:"type"`
	Title string `json:"title"`
}

// CreateCompanyResponse is returned after a company is created.
type CreateCompanyResponse struct {
	ID string `json:"id"`
}

// CreateCompany creates a company. The legacy persistence shape is retained
// while the consumer-facing port is introduced by the composition host.
func CreateCompany(ctxWithUser facade.ContextWithUser, request CreateCompanyRequest) (response CreateCompanyResponse, err error) {
	_ = request
	userID := ctxWithUser.User().GetUserID()
	if userID == "" {
		return response, fmt.Errorf("user ID is missing")
	}
	err = facade.RunReadwriteTransaction(ctxWithUser, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		// EVERY READ FIRST. Firestore requires a transaction to perform all of
		// its reads before any of its writes; a rejected read makes the client
		// refuse the COMMIT, so the company insert below would be rolled back
		// too. This read used to sit after that insert.
		userKey := dbo4userus.NewUserKey(userID)
		// &userData, not userData: dalgo unmarshals into the record's data, so a
		// map passed by value fails with "json: Unmarshal(non-pointer
		// map[string]interface {})". That was unreachable while the read below
		// was being rejected for happening after a write, so fixing the ordering
		// is what surfaced it.
		userData := make(map[string]any)
		userRecord := record.NewRecordWithData(userKey, &userData)
		if err := tx.Get(ctx, userRecord); err != nil {
			return err
		}

		key, err := record.NewKeyWithOptions("facade4meetingus", dal.WithRandomStringID(dal.RandomLength(5)))
		if err != nil {
			return err
		}
		company := record.NewRecordWithData(key, nil)
		if err = tx.Insert(ctx, company); err != nil {
			return fmt.Errorf("failed to create company record: %w", err)
		}

		return nil
	})
	return response, err
}
