package actions

import (
	"context"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// DecideProposal runs decide on a pending proposal while its row is locked, so
// an accepted or rejected proposal can never be changed by a concurrent request.
func DecideProposal(ctx context.Context, id int64, decide func(context.Context, *models.Proposal) error) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		proposal, err := model.Query[models.Proposal]().WhereEq("id", id).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if proposal.Status != models.ProposalPending {
			return web.Errorf(http.StatusConflict, "The proposal is already %s.", proposal.Status)
		}

		return decide(ctx, &proposal)
	})
}

func AcceptProposal(ctx context.Context, id int64) (models.Loan, error) {
	var loan models.Loan

	err := DecideProposal(ctx, id, func(ctx context.Context, proposal *models.Proposal) error {
		if date.Today(ctx).After(proposal.ExpiresOn) {
			return web.Errorf(http.StatusConflict, "The proposal expired on %s.", proposal.ExpiresOn)
		}

		if err := model.Update(ctx, proposal, db.Values{"status": models.ProposalAccepted}); err != nil {
			return err
		}

		loan = models.Loan{
			ProposalID:         proposal.ID,
			BorrowerName:       proposal.BorrowerName,
			BorrowerEmail:      proposal.BorrowerEmail,
			Currency:           proposal.Currency,
			Principal:          proposal.Amount,
			Fees:               proposal.Fees,
			DisbursedAmount:    proposal.DisbursedAmount,
			AnnualInterestRate: proposal.AnnualInterestRate,
			TermMonths:         proposal.TermMonths,
			MonthlyPayment:     proposal.MonthlyPayment,
			FirstPaymentDate:   proposal.FirstPaymentDate,
		}

		return model.Create(ctx, &loan)
	})

	return loan, err
}
