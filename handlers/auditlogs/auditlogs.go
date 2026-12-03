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
	entityTypes = []string{audit.Campaign, audit.Settings, audit.BrandTheme, audit.Customer, audit.Suppression}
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

	return inertia.Render("Audit/Index", inertia.Props{
		"entries":      entries,
		"page":         page,
		"more":         more,
		"filters":      map[string]any{"entity": entity, "actor": actor, "entity_id": entityID},
		"entity_types": entityTypes,
	})
}
