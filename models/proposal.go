package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type ProposalStatus string

const (
	ProposalPending  ProposalStatus = "pending"
	ProposalAccepted ProposalStatus = "accepted"
	ProposalRejected ProposalStatus = "rejected"
)

type Proposal struct {
	model.Model

	ID                 int64           `json:"id"`
	BorrowerName       string          `json:"borrower_name"`
	BorrowerEmail      string          `json:"borrower_email"`
	Currency           string          `json:"currency"`
	Amount             numeric.Decimal `json:"amount"`
	Fees               numeric.Decimal `json:"fees"`
	DisbursedAmount    numeric.Decimal `json:"disbursed_amount"`
	AnnualInterestRate numeric.Decimal `json:"annual_interest_rate"`
	TermMonths         int             `json:"term_months"`
	MonthlyPayment     numeric.Decimal `json:"monthly_payment"`
	FirstPaymentDate   *date.Date      `json:"first_payment_date"`
	ExpiresOn          date.Date       `json:"expires_on"`
	Status             ProposalStatus  `json:"status" db:",default"`
	CreatedAt          time.Time       `json:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at"`
}

// Price derives what the borrower receives and repays from the terms.
func (p *Proposal) Price() {
	p.Amount = p.Amount.Round(2)
	p.Fees = p.Fees.Round(2)
	p.DisbursedAmount = p.Amount.Sub(p.Fees)
	p.MonthlyPayment = installment(p.Amount, p.AnnualInterestRate, p.TermMonths)
}

// installment is the fixed payment of an amortized loan, rounded to cents.
func installment(amount, annualRate numeric.Decimal, months int) numeric.Decimal {
	const precision = 20

	if annualRate.IsZero() {
		return amount.Div(numeric.FromInt(int64(months)), 2)
	}

	one := numeric.FromInt(1)
	rate := annualRate.Div(numeric.FromInt(1200), precision)

	growth := one
	for range months {
		growth = growth.Mul(one.Add(rate)).Round(precision)
	}

	return amount.Mul(rate).Mul(growth).Div(growth.Sub(one), 2)
}
