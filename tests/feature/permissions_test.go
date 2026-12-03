package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsAreSentToTheLoginPage(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, factories.Admin)

	for _, path := range []string{"/", "/dashboard", "/campaigns", "/settings/ai", "/users", "/account"} {
		client.Get(path).AssertRedirect("/login")
	}
	client.Post("/campaigns", url.Values{"brief": {"İstanbul'a %20 indirim"}}).AssertRedirect("/login")
}

func TestEachPartNeedsItsOwnPermission(t *testing.T) {
	client := tests.New(t)
	viewer := tests.UserWith(client, models.ViewCampaigns)
	campaign := client.Create(factories.Campaign)
	as := client.ActingAs(&viewer)

	as.Get("/campaigns").AssertOK()
	as.Get(fmt.Sprintf("/campaigns/%d", campaign.ID)).AssertOK()

	as.Get("/campaigns/create").AssertForbidden()
	as.Post(fmt.Sprintf("/campaigns/%d/approvals", campaign.ID), url.Values{"part": {"plan"}, "decision": {"approved"}}).
		AssertForbidden()
	as.Post(fmt.Sprintf("/campaigns/%d/schedule", campaign.ID), url.Values{"when": {"now"}}).AssertForbidden()
	as.Get("/dashboard").AssertForbidden()
	as.Get("/segments/lab").AssertForbidden()
	as.Get("/themes").AssertForbidden()
	as.Get("/settings/brand").AssertForbidden()
	as.Get("/settings/ai").AssertForbidden()
	as.Get("/audit").AssertForbidden()
	as.Get("/users").AssertForbidden()
}

func TestAnApproverMayApproveButNotSend(t *testing.T) {
	client := tests.New(t)
	approver := tests.UserWith(client, models.ViewCampaigns, models.ApproveCampaigns)
	campaign, _ := reviewedCampaign(t, client)
	as := client.ActingAs(&approver)

	as.Post(fmt.Sprintf("/campaigns/%d/approvals", campaign.ID), url.Values{"part": {"plan"}, "decision": {"approved"}}).
		AssertRedirect(fmt.Sprintf("/campaigns/%d", campaign.ID))
	client.AssertDatabaseHas("campaigns", db.Values{"id": campaign.ID, "plan_approval": "approved"})
	client.AssertDatabaseHas("audit_logs", db.Values{"entity_id": campaign.ID, "action": "approval.changed", "user_id": approver.ID})

	as.Post(fmt.Sprintf("/campaigns/%d/cancellation", campaign.ID), nil).AssertForbidden()
}

func TestOnlyTheAdminManagesUsersEvenWithEveryPermission(t *testing.T) {
	client := tests.New(t)
	everything := tests.UserWith(client, models.AllPermissions()...)

	client.ActingAs(&everything).Get("/users").AssertForbidden()
	client.ActingAs(&everything).Get("/settings/ai").AssertOK()
}

func TestTheHomePageIsTheFirstPartTheUserMayOpen(t *testing.T) {
	client := tests.New(t)
	lab := tests.UserWith(client, models.UseSegmentLab, models.ViewAudit)
	nothing := tests.UserWith(client)

	client.ActingAs(&lab).Get("/").AssertRedirect("/segments/lab")
	client.ActingAs(&nothing).Get("/").AssertRedirect("/account")
	client.ActingAs(&nothing).Get("/account").AssertOK()
}

func TestPagesShareThePermissionsForTheFrontend(t *testing.T) {
	client := tests.New(t)
	viewer := tests.UserWith(client, models.ViewCampaigns, models.CreateCampaigns)
	admin := client.Create(factories.User, factories.Admin)

	client.ActingAs(&viewer).Get("/campaigns").
		AssertProp("auth.user.is_admin", false).
		AssertProp("auth.permissions", []any{"campaigns.view", "campaigns.create"})
	client.ActingAs(&admin).Get("/campaigns").
		AssertProp("auth.user.is_admin", true).
		AssertProp("auth.permissions.10", "audit.view")
}
