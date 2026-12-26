package factories

import (
	"go.laravel.com/date"
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

var Proposal = factory.New(func(fake *factory.Faker) models.Proposal {
	proposal := models.Proposal{
		BorrowerName:       fake.Name(),
		BorrowerEmail:      fake.Email(),
		Currency:           "USD",
		Fees:               numeric.MustParse("150.00"),
		ExpiresOn:          date.Of(fake.Now()).AddDays(7),
		Amount:             numeric.MustParse("10000.00"),
		AnnualInterestRate: numeric.MustParse("12.50"),
		TermMonths:         24,
		Status:             models.ProposalPending,
	}
	proposal.Price()

	return proposal
})
