package models

import "slices"

// Permission is one part of the application a user may use. The admin gives each user
// their own set; there are no roles, because the parts are few (ADR-0012). The frontend
// reads the same names to build its CASL abilities (resources/js/abilities.ts).
type Permission string

const (
	ViewDashboard    Permission = "dashboard.view"
	ViewCampaigns    Permission = "campaigns.view"
	CreateCampaigns  Permission = "campaigns.create"
	EditCampaigns    Permission = "campaigns.edit"
	ApproveCampaigns Permission = "campaigns.approve"
	SendCampaigns    Permission = "campaigns.send"
	UseSegmentLab    Permission = "segments.lab"
	ManageThemes     Permission = "themes.manage"
	ManageBrand      Permission = "settings.brand"
	ManageAI         Permission = "settings.ai"
	ViewAudit        Permission = "audit.view"
)

type permissionInfo struct {
	label, description string
}

var permissions = []Permission{
	ViewDashboard, ViewCampaigns, CreateCampaigns, EditCampaigns, ApproveCampaigns, SendCampaigns,
	UseSegmentLab, ManageThemes, ManageBrand, ManageAI, ViewAudit,
}

var permissionInfos = map[Permission]permissionInfo{
	ViewDashboard:    {"Dashboard", "Son 7/30/90 günün özetini görür."},
	ViewCampaigns:    {"Kampanyaları görme", "Kampanya listesi, detayları ve sonuçları."},
	CreateCampaigns:  {"Kampanya oluşturma", "Brief yazar, Claude'un sorularını cevaplar."},
	EditCampaigns:    {"Kampanya düzenleme", "Plan, segment ve içeriği düzenler, yeniden ürettirir, sonuç özeti ister."},
	ApproveCampaigns: {"Kampanya onaylama", "Plan, segment ve içerikleri onaylar ya da reddeder."},
	SendCampaigns:    {"Gönderim", "Onaylı kampanyayı planlar, zamanını değiştirir, iptal eder, yeniden dener."},
	UseSegmentLab:    {"Segment Lab", "Kampanyadan bağımsız segment tarifler ve önizler."},
	ManageThemes:     {"Temalar", "E-posta temalarını görür ve düzenler."},
	ManageBrand:      {"Marka ayarları", "Marka adı, site adresi, ret metni."},
	ManageAI:         {"AI ayarları", "Claude modeli ve yedek model; maliyet tablosu."},
	ViewAudit:        {"Denetim kaydı", "Kim neyi ne zaman değiştirdi."},
}

func AllPermissions() []Permission {
	return slices.Clone(permissions)
}

func (p Permission) Valid() bool {
	return slices.Contains(permissions, p)
}

func (p Permission) Label() string {
	return permissionInfos[p].label
}

// PermissionOption is what the user management form lists.
type PermissionOption struct {
	Name        Permission `json:"name"`
	Label       string     `json:"label"`
	Description string     `json:"description"`
}

func PermissionOptions() []PermissionOption {
	options := make([]PermissionOption, 0, len(permissions))
	for _, p := range permissions {
		info := permissionInfos[p]
		options = append(options, PermissionOption{Name: p, Label: info.label, Description: info.description})
	}

	return options
}
