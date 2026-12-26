package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type LoanStatus string

const (
	LoanActive    LoanStatus = "active"
	LoanSuspended LoanStatus = "suspended"
	LoanPaid      LoanStatus = "paid"
)

// Loan keeps its own copy of the terms the borrower accepted.
type Loan struct {
	model.Model

	ID                 int64           `json:"id"`
	ProposalID         int64           `json:"proposal_id"`
	BorrowerName       string          `json:"borrower_name"`
	BorrowerEmail      string          `json:"borrower_email"`
	Currency           string          `json:"currency"`
	Principal          numeric.Decimal `json:"principal"`
	Fees               numeric.Decimal `json:"fees"`
	DisbursedAmount    numeric.Decimal `json:"disbursed_amount"`
	AnnualInterestRate numeric.Decimal `json:"annual_interest_rate"`
	TermMonths         int             `json:"term_months"`
	MonthlyPayment     numeric.Decimal `json:"monthly_payment"`
	FirstPaymentDate   *date.Date      `json:"first_payment_date"`
	Status             LoanStatus      `json:"status" db:",default"`
	CreatedAt          time.Time       `json:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at"`
}
