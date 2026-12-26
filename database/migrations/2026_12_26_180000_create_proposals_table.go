package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProposalsTable(ctx context.Context) error {
	return schema.Create(ctx, "proposals", func(table *schema.Blueprint) {
		table.ID()
		table.String("borrower_name")
		table.String("borrower_email")
		table.String("currency")
		table.Decimal("amount", 12, 2)
		table.Decimal("fees", 12, 2)
		table.Decimal("disbursed_amount", 12, 2)
		table.Decimal("annual_interest_rate", 5, 2)
		table.Integer("term_months")
		table.Decimal("monthly_payment", 12, 2)
		table.Date("first_payment_date").Nullable()
		table.Date("expires_on")
		table.String("status").Default("pending")
		table.Timestamps()
	})
}
