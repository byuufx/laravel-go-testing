package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_26_171346_create_tasks_table", Run: createTasksTable},
	{Name: "2026_12_26_180000_create_proposals_table", Run: createProposalsTable},
	{Name: "2026_12_26_180001_create_loans_table", Run: createLoansTable},
}
