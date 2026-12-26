package proposals

import (
	"context"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const (
	maxAmount = 1_000_000_000
	maxRate   = 100
	maxMonths = 600
	validDays = 7
)

type StoreProposal struct {
	BorrowerName       string          `json:"borrower_name"`
	BorrowerEmail      string          `json:"borrower_email"`
	Currency           string          `json:"currency"`
	Amount             numeric.Decimal `json:"amount"`
	Fees               numeric.Decimal `json:"fees"`
	AnnualInterestRate numeric.Decimal `json:"annual_interest_rate"`
	TermMonths         int             `json:"term_months"`
	FirstPaymentDate   *date.Date      `json:"first_payment_date"`
	ExpiresOn          *date.Date      `json:"expires_on"`
}

func (f *StoreProposal) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.BorrowerName, rule.Required, rule.Max(255)),
		rule.Field(&f.BorrowerEmail, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Currency, rule.Required, rule.Regex(`^[A-Z]{3}$`)),
		rule.Field(&f.Amount, rule.Required, rule.Between(0.01, maxAmount), rule.MultipleOf(0.01)),
		rule.Field(&f.Fees, rule.Between(0, maxAmount), rule.MultipleOf(0.01)),
		rule.Field(&f.AnnualInterestRate, rule.Required, rule.Between(0, maxRate), rule.MultipleOf(0.01)),
		rule.Field(&f.TermMonths, rule.Required, rule.Between(1, maxMonths)),
		rule.Field(&f.FirstPaymentDate, rule.AfterToday),
		rule.Field(&f.ExpiresOn, rule.TodayOrAfter),
	)
}

type UpdateProposal struct {
	BorrowerName       validation.Sometimes[string]          `json:"borrower_name"`
	BorrowerEmail      validation.Sometimes[string]          `json:"borrower_email"`
	Currency           validation.Sometimes[string]          `json:"currency"`
	Amount             validation.Sometimes[numeric.Decimal] `json:"amount"`
	Fees               validation.Sometimes[numeric.Decimal] `json:"fees"`
	AnnualInterestRate validation.Sometimes[numeric.Decimal] `json:"annual_interest_rate"`
	TermMonths         validation.Sometimes[int]             `json:"term_months"`
	FirstPaymentDate   validation.Sometimes[*date.Date]      `json:"first_payment_date"`
	ExpiresOn          validation.Sometimes[date.Date]       `json:"expires_on"`
}

func (f *UpdateProposal) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.BorrowerName, rule.Required, rule.Max(255)),
		rule.Field(&f.BorrowerEmail, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Currency, rule.Required, rule.Regex(`^[A-Z]{3}$`)),
		rule.Field(&f.Amount, rule.Required, rule.Between(0.01, maxAmount), rule.MultipleOf(0.01)),
		rule.Field(&f.Fees, rule.Required, rule.Between(0, maxAmount), rule.MultipleOf(0.01)),
		rule.Field(&f.AnnualInterestRate, rule.Required, rule.Between(0, maxRate), rule.MultipleOf(0.01)),
		rule.Field(&f.TermMonths, rule.Required, rule.Between(1, maxMonths)),
		rule.Field(&f.FirstPaymentDate, rule.AfterToday),
		rule.Field(&f.ExpiresOn, rule.Required, rule.TodayOrAfter),
	)
}

func Index(r *web.Request) *web.Response {
	proposals, err := model.Query[models.Proposal]().OrderByDesc("id").Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(proposals)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreProposal]()
	if err != nil {
		return web.Fail(err)
	}

	proposal := models.Proposal{
		BorrowerName:       form.BorrowerName,
		BorrowerEmail:      form.BorrowerEmail,
		Currency:           form.Currency,
		Amount:             form.Amount,
		Fees:               form.Fees,
		AnnualInterestRate: form.AnnualInterestRate,
		TermMonths:         form.TermMonths,
		FirstPaymentDate:   form.FirstPaymentDate,
		ExpiresOn:          date.Today(r).AddDays(validDays),
	}
	if form.ExpiresOn != nil {
		proposal.ExpiresOn = *form.ExpiresOn
	}
	if err := price(&proposal); err != nil {
		return web.Fail(err)
	}

	if err := model.Create(r, &proposal); err != nil {
		return web.Fail(err)
	}

	return web.Created(proposal)
}

func Show(r *web.Request) *web.Response {
	proposal, err := model.FromRoute[models.Proposal](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(proposal)
}

func Update(r *web.Request) *web.Response {
	proposal, err := model.FromRoute[models.Proposal](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateProposal]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.DecideProposal(r, proposal.ID, func(ctx context.Context, locked *models.Proposal) error {
		if err := model.Update(ctx, locked, db.Values{
			"borrower_name":        form.BorrowerName,
			"borrower_email":       form.BorrowerEmail,
			"currency":             form.Currency,
			"fees":                 form.Fees,
			"first_payment_date":   form.FirstPaymentDate,
			"expires_on":           form.ExpiresOn,
			"amount":               form.Amount,
			"annual_interest_rate": form.AnnualInterestRate,
			"term_months":          form.TermMonths,
		}); err != nil {
			return err
		}
		// An error here rolls back the update above...
		if err := price(locked); err != nil {
			return err
		}
		if err := model.Save(ctx, locked); err != nil {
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

// Destroy keeps accepted proposals, which are the record of what was agreed.
func Destroy(r *web.Request) *web.Response {
	proposal, err := model.FromRoute[models.Proposal](r)
	if err != nil {
		return web.Fail(err)
	}

	deleted, err := model.Query[models.Proposal]().
		WhereEq("id", proposal.ID).
		Where("status", "!=", models.ProposalAccepted).
		Delete(r)
	if err != nil {
		return web.Fail(err)
	}
	if deleted == 0 {
		return web.Abortf(http.StatusConflict, "An accepted proposal cannot be deleted.")
	}

	return web.NoContent()
}

func price(proposal *models.Proposal) error {
	if proposal.Fees.Cmp(proposal.Amount) >= 0 {
		return web.Errorf(http.StatusUnprocessableEntity, "The fees must be less than the amount.")
	}
	proposal.Price()

	return nil
}
