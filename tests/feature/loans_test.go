package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestALoanCanBeListedShownPaidAndDeleted(t *testing.T) {
	client := tests.New(t)
	proposal := client.Create(factories.Proposal)
	client.PostJSON(fmt.Sprintf("/api/proposals/%d/acceptance", proposal.ID), nil).AssertCreated()

	loan, err := model.Query[models.Loan]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	url := fmt.Sprintf("/api/loans/%d", loan.ID)

	client.GetJSON("/api/loans").AssertOK().AssertJSONCount("data", 1)
	client.GetJSON(url).AssertOK().AssertJSONPath("borrower_name", proposal.BorrowerName)

	client.DeleteJSON(url).AssertConflict()
	client.PatchJSON(url, map[string]any{"status": "lost"}).AssertInvalid("status")
	client.PatchJSON(url, map[string]any{"status": "suspended"}).AssertOK()
	client.PatchJSON(url, map[string]any{"status": "active"}).AssertOK()
	client.PatchJSON(url, map[string]any{"status": "paid", "principal": 1}).
		AssertOK().
		AssertJSONPath("status", "paid").
		AssertJSONPath("principal", "10000.00")

	client.DeleteJSON(url).AssertNoContent()
	client.GetJSON(url).AssertNotFound()
}

func TestALoanCannotBeCreatedDirectly(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/loans", map[string]any{}).AssertStatus(405)
}
