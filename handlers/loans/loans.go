package loans

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// The terms were agreed in the proposal, so only the status can change.
type UpdateLoan struct {
	Status models.LoanStatus `json:"status"`
}

func (f *UpdateLoan) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In(models.LoanActive, models.LoanSuspended, models.LoanPaid)),
	)
}

func Index(r *web.Request) *web.Response {
	loans, err := model.Query[models.Loan]().OrderByDesc("id").Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(loans)
}

func Show(r *web.Request) *web.Response {
	loan, err := model.FromRoute[models.Loan](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(loan)
}

func Update(r *web.Request) *web.Response {
	loan, err := model.FromRoute[models.Loan](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateLoan]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &loan, db.Values{"status": form.Status}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(loan)
}

func Destroy(r *web.Request) *web.Response {
	loan, err := model.FromRoute[models.Loan](r)
	if err != nil {
		return web.Fail(err)
	}

	deleted, err := model.Query[models.Loan]().
		WhereEq("id", loan.ID).
		WhereEq("status", models.LoanPaid).
		Delete(r)
	if err != nil {
		return web.Fail(err)
	}
	if deleted == 0 {
		return web.Abortf(http.StatusConflict, "Only a paid loan can be deleted.")
	}

	return web.NoContent()
}
