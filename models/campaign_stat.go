package models

// CampaignStat is a read-only row of the campaign_stats view.
type CampaignStat struct {
	ID            int64 `json:"campaign_id" db:"campaign_id"`
	TotalMessages int64 `json:"total_messages"`
	Queued        int64 `json:"queued"`
	Sent          int64 `json:"sent"`
	Failed        int64 `json:"failed"`
	Delivered     int64 `json:"delivered"`
	Opened        int64 `json:"opened"`
	Clicked       int64 `json:"clicked"`
	Converted     int64 `json:"converted"`
	Unsubscribed  int64 `json:"unsubscribed"`
	Skipped       int64 `json:"skipped"`
}

func (CampaignStat) TableName() string {
	return "campaign_stats"
}
