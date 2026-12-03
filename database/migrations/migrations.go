package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_03_165926_create_workflow_tables", Run: createWorkflowTables},
	{Name: "2026_12_03_165928_create_customer_tables", Run: createCustomerTables},
	{Name: "2026_12_03_165930_create_campaign_tables", Run: createCampaignTables},
	{Name: "2026_12_03_165932_create_messaging_tables", Run: createMessagingTables},
	{Name: "2026_12_03_165934_create_ai_and_log_tables", Run: createAiAndLogTables},
	{Name: "2026_12_03_165936_create_reporting_views", Run: createReportingViews},
	{Name: "2026_12_03_172154_create_settings_table", Run: createSettingsTable},
	{Name: "2026_12_03_175523_add_default_brand_theme", Run: addDefaultBrandTheme},
	{Name: "2026_12_03_181041_add_review_state_to_campaigns", Run: addReviewStateToCampaigns},
	{Name: "2026_12_03_213000_add_sending_state", Run: addSendingState},
	{Name: "2026_12_03_224500_add_campaign_summaries", Run: addCampaignSummaries},
	{Name: "2026_12_04_090000_add_user_access", Run: addUserAccess},
}
