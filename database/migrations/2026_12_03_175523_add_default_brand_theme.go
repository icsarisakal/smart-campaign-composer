package migrations

import (
	"context"

	"go.laravel.com/model"

	"app/models"
	"app/theme"
)

// The app needs a default e-mail theme before any campaign can render, so it ships
// with the schema rather than the seeder.
func addDefaultBrandTheme(ctx context.Context) error {
	t := models.BrandTheme{Name: "Varsayılan", HTML: theme.DefaultHTML, CSS: theme.DefaultCSS, IsDefault: true}
	if err := model.Create(ctx, &t); err != nil {
		return err
	}

	return model.Create(ctx, &models.ThemeRevision{
		BrandThemeID: t.ID, HTML: t.HTML, CSS: t.CSS, Source: models.FromManual,
	})
}
