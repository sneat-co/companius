package facade4companius

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/dal-go/dalgo/dal"
	dalrecord "github.com/dal-go/record"
	"github.com/sneat-co/sneat-core-modules/userus/dbo4userus"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
)

// TestCreateCompany_readsUserBeforeWriting is the regression test for the
// read-after-write violation in CreateCompany (sneat-co/companius#3).
//
// The closure inserted the company record and then read the caller's user
// record. Firestore requires every read in a transaction to precede every
// write, so the read was rejected and the client refused the commit — meaning
// the company was not created either.
//
// The path is UNCONDITIONAL: every execution of CreateCompany hit it. It has
// not been failing in production only because nothing calls CreateCompany yet
// (no HTTP route, no bot command, no other package — checked fleet-wide).
// This test is what makes that safe: the facade is now proven to work before
// anyone wires it up, rather than breaking on the day they do.
//
// The pre-existing test only covers the missing-user-ID guard and never enters
// the transaction, which is why the defect was never observed.
func TestCreateCompany_readsUserBeforeWriting(t *testing.T) {
	const userID = "u1"

	db := sneatcoretesting.NewMemoryDB()
	ctx := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), db), userID)

	// CreateCompany reads the caller's user record, so it has to exist.
	seedUserRecord(t, db, userID)

	if _, err := CreateCompany(ctx, CreateCompanyRequest{Type: "ltd", Title: "Acme"}); err != nil {
		t.Fatalf("CreateCompany failed: %v", err)
	}

	// The transaction must actually have COMMITTED. Asserting the company was
	// persisted, not merely that no error came back, is the point: the rejected
	// read discarded the insert along with itself.
	companies := queryCompanies(t, db)
	if len(companies) != 1 {
		t.Fatalf("expected exactly 1 company record after CreateCompany, got %d", len(companies))
	}
}

func seedUserRecord(t *testing.T, db dal.DB, userID string) {
	t.Helper()
	rec := dalrecord.NewRecordWithData(dbo4userus.NewUserKey(userID), map[string]any{"title": "User One"})
	if err := db.RunReadwriteTransaction(context.Background(),
		func(ctx context.Context, tx dal.ReadwriteTransaction) error {
			return tx.Set(ctx, rec)
		}); err != nil {
		t.Fatalf("failed to seed user record: %v", err)
	}
}

// queryCompanies reads the collection CreateCompany writes into. The company
// key carries a random id, so the record cannot be fetched by key.
func queryCompanies(t *testing.T, db dal.DB) []dalrecord.Record {
	t.Helper()
	q := dal.From(dal.NewRootCollectionRef("facade4meetingus", "")).
		NewQuery().
		SelectIntoRecord(func() dalrecord.Record {
			data := map[string]any{}
			return dalrecord.NewRecordWithData(
				dalrecord.NewIncompleteKey("facade4meetingus", reflect.String, nil),
				&data, // pointer: dalgo unmarshals into it
			).SetError(nil)
		})
	records, err := dal.ExecuteQueryAndReadAllToRecords(context.Background(), q, db)
	if err != nil {
		t.Fatalf("failed to query companies: %v", err)
	}
	return records
}

func TestCreateCompany_UserNotFound(t *testing.T) {
	const userID = "u_not_found"
	db := sneatcoretesting.NewMemoryDB()
	ctx := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), db), userID)

	if _, err := CreateCompany(ctx, CreateCompanyRequest{Type: "ltd", Title: "Acme"}); err == nil {
		t.Fatalf("expected error when user record does not exist, got nil")
	}
}

type mockInsertErrorTx struct {
	dal.ReadwriteTransaction
}

func (m mockInsertErrorTx) Insert(ctx context.Context, record dalrecord.Record, opts ...dal.InsertOption) error {
	return errors.New("simulated insert error")
}

type mockInsertErrorDB struct {
	dal.DB
}

func (m mockInsertErrorDB) RunReadwriteTransaction(ctx context.Context, f func(ctx context.Context, tx dal.ReadwriteTransaction) error, opts ...dal.TransactionOption) error {
	return m.DB.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return f(ctx, mockInsertErrorTx{ReadwriteTransaction: tx})
	}, opts...)
}

func TestCreateCompany_InsertError(t *testing.T) {
	const userID = "u1"
	memDB := sneatcoretesting.NewMemoryDB()
	seedUserRecord(t, memDB, userID)
	db := mockInsertErrorDB{DB: memDB}
	ctx := facade.NewContextWithUserID(facade.WithSneatDB(context.Background(), db), userID)

	if _, err := CreateCompany(ctx, CreateCompanyRequest{Type: "ltd", Title: "Acme"}); err == nil {
		t.Fatalf("expected error when company insert fails, got nil")
	}
}
