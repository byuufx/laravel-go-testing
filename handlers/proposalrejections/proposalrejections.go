package proposalrejections

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	proposal, err := model.FromRoute[models.Proposal](r)
	if err != nil {
		return web.Fail(err)
	}

	err = actions.DecideProposal(r, proposal.ID, func(ctx context.Context, locked *models.Proposal) error {
		if err := model.Update(ctx, locked, db.Values{"status": models.ProposalRejected}); err != nil {
			return err
		}
		proposal = *locked

		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(proposal)
}
