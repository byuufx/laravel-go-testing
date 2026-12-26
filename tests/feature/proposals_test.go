package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func proposalInput() map[string]any {
	return map[string]any{
		"borrower_name":        "Ada Lovelace",
		"borrower_email":       "ada@example.com",
		"currency":             "EUR",
		"fees":                 "100.00",
		"amount":               "5000.50",
		"annual_interest_rate": "9.75",
		"term_months":          12,
	}
}

func TestProposalsAreListed(t *testing.T) {
	client := tests.New(t)
	client.CreateMany(2, factories.Proposal)

	client.GetJSON("/api/proposals").AssertOK().AssertJSONCount("data", 2)
}

func TestAProposalCanBeCreated(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/proposals", proposalInput()).
		AssertCreated().
		AssertJSONPath("amount", "5000.50").
		AssertJSONPath("status", "pending")

	client.AssertDatabaseHas("proposals", db.Values{"borrower_name": "Ada Lovelace"})
}

func TestAProposalMayBeInterestFree(t *testing.T) {
	client := tests.New(t)
	input := proposalInput()
	input["annual_interest_rate"] = 0

	client.PostJSON("/api/proposals", input).AssertCreated()
}

func TestAProposalRequiresEveryTerm(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/proposals", map[string]any{}).
		AssertInvalid("borrower_name", "borrower_email", "currency", "amount", "annual_interest_rate", "term_months")
}

func TestAProposalRejectsTermsOutOfRange(t *testing.T) {
	client := tests.New(t)

	for field, values := range map[string][]any{
		"amount":               {0, -1, "10.001", 1_000_000_001},
		"annual_interest_rate": {-1, 101},
		"term_months":          {0, 601},
		"borrower_email":       {"nope"},
		"currency":             {"eur", "EURO"},
		"fees":                 {-1},
		"first_payment_date":   {"2000-01-01"},
		"expires_on":           {"2000-01-01"},
	} {
		for _, value := range values {
			input := proposalInput()
			input[field] = value

			client.PostJSON("/api/proposals", input).AssertInvalid(field)
		}
	}
}

func TestAPendingProposalCanBeUpdated(t *testing.T) {
	client := tests.New(t)
	proposal := client.Create(factories.Proposal)
	url := fmt.Sprintf("/api/proposals/%d", proposal.ID)

	client.PatchJSON(url, map[string]any{"term_months": 36}).
		AssertOK().
		AssertJSONPath("term_months", 36).
		AssertJSONPath("borrower_name", proposal.BorrowerName)

	client.PatchJSON(url, map[string]any{"amount": 0}).AssertInvalid("amount")
}

func TestAcceptingAProposalCreatesALoan(t *testing.T) {
	client := tests.New(t)
	proposal := client.Create(factories.Proposal)

	client.PostJSON(fmt.Sprintf("/api/proposals/%d/acceptance", proposal.ID), nil).
		AssertCreated().
		AssertJSONPath("principal", "10000.00").
		AssertJSONPath("annual_interest_rate", "12.50").
		AssertJSONPath("term_months", 24).
		AssertJSONPath("status", "active")

	client.AssertDatabaseHas("proposals", db.Values{"id": proposal.ID, "status": models.ProposalAccepted})
	client.AssertDatabaseHas("loans", db.Values{"proposal_id": proposal.ID})
}

func TestAnAcceptedProposalIsFinal(t *testing.T) {
	client := tests.New(t)
	proposal := client.Create(factories.Proposal)
	url := fmt.Sprintf("/api/proposals/%d", proposal.ID)
	client.PostJSON(url+"/acceptance", nil).AssertCreated()

	client.PostJSON(url+"/acceptance", nil).AssertConflict()
	client.PostJSON(url+"/rejection", nil).AssertConflict()
	client.PatchJSON(url, map[string]any{"amount": 1}).AssertConflict()
	client.DeleteJSON(url).AssertConflict()

	client.AssertDatabaseCount("loans", 1)
}

func TestARejectedProposalCannotBeAccepted(t *testing.T) {
	client := tests.New(t)
	proposal := client.Create(factories.Proposal)
	url := fmt.Sprintf("/api/proposals/%d", proposal.ID)

	client.PostJSON(url+"/rejection", nil).AssertOK().AssertJSONPath("status", "rejected")
	client.PostJSON(url+"/acceptance", nil).AssertConflict()

	client.AssertDatabaseCount("loans", 0)
	client.DeleteJSON(url).AssertNoContent()
	client.GetJSON(url).AssertNotFound()
}

func TestAMissingProposalCannotBeAccepted(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/proposals/999999/acceptance", nil).AssertNotFound()
}

func TestAProposalIsPriced(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/proposals", proposalInput()).
		AssertCreated().
		AssertJSONPath("disbursed_amount", "4900.50").
		AssertJSONPath("monthly_payment", "439.04")

	input := proposalInput()
	input["amount"], input["annual_interest_rate"] = 1200, 0

	client.PostJSON("/api/proposals", input).AssertCreated().AssertJSONPath("monthly_payment", "100.00")
}

func TestChangingTheTermsReprices(t *testing.T) {
	client := tests.New(t)
	proposal := client.Create(factories.Proposal)
	url := fmt.Sprintf("/api/proposals/%d", proposal.ID)

	client.PatchJSON(url, map[string]any{"annual_interest_rate": 0, "term_months": 10, "fees": 0}).
		AssertOK().
		AssertJSONPath("monthly_payment", "1000.00").
		AssertJSONPath("disbursed_amount", "10000.00")
}

func TestFeesMustBeLessThanTheAmount(t *testing.T) {
	client := tests.New(t)
	input := proposalInput()
	input["fees"] = "5000.50"
	client.PostJSON("/api/proposals", input).AssertUnprocessable()

	proposal := client.Create(factories.Proposal)
	client.PatchJSON(fmt.Sprintf("/api/proposals/%d", proposal.ID), map[string]any{"amount": 100}).AssertUnprocessable()

	client.AssertDatabaseHas("proposals", db.Values{"id": proposal.ID, "amount": proposal.Amount})
}

func TestAnExpiredProposalCannotBeAccepted(t *testing.T) {
	client := tests.New(t)
	proposal := client.Create(factories.Proposal)
	client.Travel(8 * 24 * time.Hour)

	client.PostJSON(fmt.Sprintf("/api/proposals/%d/acceptance", proposal.ID), nil).AssertConflict()

	client.AssertDatabaseCount("loans", 0)
}
