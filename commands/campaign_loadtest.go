package commands

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/db"

	"app/loadtest"
	"app/models"
	"app/sending"
)

// CampaignLoadTest sends a campaign prepared without Claude through the real queue,
// workers, rate limits and mock provider, and reports how fast it went. Run it
// against the development stack only: it messages every customer it selects.
type CampaignLoadTest struct {
	channels string
	cities   string
	abTest   bool
	export   string
}

func (*CampaignLoadTest) Name() string { return "campaign:load-test" }
func (*CampaignLoadTest) Description() string {
	return "Send a campaign prepared without Claude and measure the send (development only)"
}

func (l *CampaignLoadTest) Flags(flags *flag.FlagSet) {
	flags.StringVar(&l.channels, "channels", "sms,email", "Comma-separated channels: sms, email")
	flags.StringVar(&l.cities, "cities", "", "Comma-separated cities; empty reaches every customer")
	flags.BoolVar(&l.abTest, "ab", false, "Split e-mail recipients between two variants")
	flags.StringVar(&l.export, "export", "", "Write the sent messages' provider IDs here, for the webhook load test")
}

func (l *CampaignLoadTest) Run(ctx context.Context, c *console.Console) error {
	options := loadtest.Options{ABTest: l.abTest}
	for _, ch := range strings.Split(l.channels, ",") {
		options.Channels = append(options.Channels, models.Channel(strings.TrimSpace(ch)))
	}
	if l.cities != "" {
		for _, city := range strings.Split(l.cities, ",") {
			options.Cities = append(options.Cities, strings.TrimSpace(city))
		}
	}

	campaign, err := loadtest.Prepare(ctx, options)
	if err != nil {
		return err
	}
	c.Infof("Campaign %d prepared: %s", campaign.ID, campaign.Name)

	started := time.Now()
	result, err := sending.Start(ctx, campaign.ID)
	if err != nil {
		return err
	}
	c.Linef("%d messages written in %s", result.Messages, time.Since(started).Round(time.Millisecond))

	dispatched := time.Now()
	if err := sending.Dispatch(ctx, campaign.ID); err != nil {
		return err
	}
	for {
		finished, err := sending.Finished(ctx, campaign.ID)
		if err != nil {
			return err
		}
		if finished {
			break
		}
		queued, err := db.SelectOne[int64](ctx, "select count(*) from messages where campaign_id = ? and status = 'queued'", campaign.ID)
		if err != nil {
			return err
		}
		c.Linef("%6.0fs  %d queued", time.Since(dispatched).Seconds(), queued)
		time.Sleep(5 * time.Second)
	}
	elapsed := time.Since(dispatched)
	if err := sending.Complete(ctx, campaign.ID); err != nil {
		return err
	}

	if err := l.report(ctx, c, campaign.ID, elapsed); err != nil {
		return err
	}
	if l.export != "" {
		return exportProviderIDs(ctx, campaign.ID, l.export)
	}

	return nil
}

func (l *CampaignLoadTest) report(ctx context.Context, c *console.Console, campaignID int64, elapsed time.Duration) error {
	type row struct {
		Channel  string
		Messages int64
		Sent     int64
		Failed   int64
		Skipped  int64
		Attempts int64
		Seconds  float64
	}
	rows, err := db.Select[row](ctx, `select channel, count(*) as messages,
			count(*) filter (where provider_msg_id is not null) as sent,
			count(*) filter (where status = 'failed') as failed,
			count(*) filter (where status = 'skipped') as skipped,
			coalesce(sum(attempts), 0) as attempts,
			coalesce(extract(epoch from max(sent_at) - min(sent_at)), 0)::float8 as seconds
		from messages where campaign_id = ? group by channel order by channel desc`, campaignID)
	if err != nil {
		return err
	}

	table := make([][]string, 0, len(rows))
	for _, r := range rows {
		rate := 0.0
		if r.Seconds > 0 {
			rate = float64(r.Sent) / r.Seconds
		}
		table = append(table, []string{
			r.Channel, fmt.Sprint(r.Messages), fmt.Sprint(r.Sent), fmt.Sprint(r.Failed), fmt.Sprint(r.Skipped),
			fmt.Sprint(r.Attempts - r.Sent - r.Failed), fmt.Sprintf("%.0f s", r.Seconds), fmt.Sprintf("%.1f/s", rate),
		})
	}
	c.Table([]string{"Channel", "Messages", "Sent", "Failed", "Skipped", "Retried", "First to last send", "Rate"}, table)
	c.Infof("Batch finished %s after dispatch.", elapsed.Round(time.Second))

	return nil
}

// exportProviderIDs writes the campaign's provider message IDs as JSON, for k6.
func exportProviderIDs(ctx context.Context, campaignID int64, path string) error {
	type sent struct {
		Channel string `json:"channel"`
		ID      string `json:"id"`
	}
	ids, err := db.Select[sent](ctx, `select channel, provider_msg_id as id from messages
		where campaign_id = ? and provider_msg_id is not null order by id`, campaignID)
	if err != nil {
		return err
	}
	encoded, err := json.Marshal(ids)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	return os.WriteFile(path, encoded, 0o644)
}
