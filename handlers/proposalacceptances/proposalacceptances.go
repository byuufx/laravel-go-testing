package proposalacceptances

import (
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

	loan, err := actions.AcceptProposal(r, proposal.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(loan)
}
