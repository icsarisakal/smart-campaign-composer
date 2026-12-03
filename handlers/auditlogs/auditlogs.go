// Package auditlogs lists the audit log, newest first, filtered by entity and actor.
package auditlogs

import (
	"slices"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
)

const perPage = 50

var (
	entityTypes = []string{audit.Campaign, audit.Settings, audit.BrandTheme, audit.Customer, audit.Suppression, audit.User}
	actors      = []models.Actor{models.ByUser, models.BySystem, models.ByAI}
)

func Index(r *web.Request) *web.Response {
	query := r.URL.Query()
	entity, actor := query.Get("entity"), models.Actor(query.Get("actor"))
	entityID, _ := strconv.ParseInt(query.Get("entity_id"), 10, 64)
	page, err := strconv.Atoi(query.Get("page"))
	if err != nil || page < 1 {
		page = 1
	}

	q := model.Query[models.AuditLog]()
	if slices.Contains(entityTypes, entity) {
		q = q.WhereEq("entity_type", entity)
		if entityID > 0 {
			q = q.WhereEq("entity_id", entityID)
		}
	}
	if slices.Contains(actors, actor) {
		q = q.WhereEq("actor", actor)
	}
	// One extra row says whether there is a next page.
	entries, err := q.OrderByDesc("id").Offset((page - 1) * perPage).Limit(perPage + 1).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	more := len(entries) > perPage
	if more {
		entries = entries[:perPage]
	}

	names, err := userNames(r, entries)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Audit/Index", inertia.Props{
		"entries":      entries,
		"users":        names,
		"page":         page,
		"more":         more,
		"filters":      map[string]any{"entity": entity, "actor": actor, "entity_id": entityID},
		"entity_types": entityTypes,
	})
}

// userNames maps the IDs of the users who made the listed changes to their names.
func userNames(r *web.Request, entries []models.AuditLog) (map[string]string, error) {
	var ids []int64
	for _, e := range entries {
		if e.UserID != nil && !slices.Contains(ids, *e.UserID) {
			ids = append(ids, *e.UserID)
		}
	}
	names := map[string]string{}
	if len(ids) == 0 {
		return names, nil
	}

	users, err := model.Query[models.User]().WhereIn("id", ids).Get(r)
	if err != nil {
		return nil, err
	}
	for _, u := range users {
		names[strconv.FormatInt(u.ID, 10)] = u.Name
	}

	return names, nil
}
