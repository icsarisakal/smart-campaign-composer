package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Sending needs a suppression list checked at send time, a skipped state for messages
// dropped then, the sending and sent stages, the campaign's batch to cancel, and the
// provider's event ID so a repeated webhook is counted once.
func addSendingState(ctx context.Context) error {
	err := schema.Create(ctx, "suppressions", func(table *schema.Blueprint) {
		table.ID()
		table.Enum("channel", "sms", "email")
		table.String("address")
		table.Enum("reason", "bounce", "complaint", "manual")
		table.Timestamp("created_at").Nullable()

		table.Unique("channel", "address")
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "campaigns", func(table *schema.Blueprint) {
		table.String("send_batch_id").Length(64).Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "message_events", func(table *schema.Blueprint) {
		table.String("provider_event_id").Length(100).Nullable().Unique()
	})
	if err != nil {
		return err
	}

	// Changing an enum column through the schema builder alters its type, which
	// PostgreSQL refuses for a column a view reads (campaign_stats reads
	// messages.status), so only the checks are replaced.
	return execAll(ctx,
		`alter table messages drop constraint messages_status_check,
			add constraint messages_status_check check (status in ('queued', 'sent', 'delivered', 'failed', 'skipped'))`,
		`alter table campaigns drop constraint campaigns_stage_check,
			add constraint campaigns_stage_check check (stage in ('generating', 'clarifying', 'review', 'scheduled', 'ready_to_send', 'sending', 'sent', 'failed', 'cancelled'))`,
		customerSegmentViewWithSuppressions,
		campaignStatsViewWithSkipped,
	)
}

// v_customer_segment gains sms_suppressed and email_suppressed, so the segment
// preview and the sender share one rule for who is reachable.
const customerSegmentViewWithSuppressions = `
create or replace view v_customer_segment as
select
	c.id as customer_id,
	c.external_id,
	c.first_name,
	c.last_name,
	c.email,
	c.phone,
	c.gender,
	c.birth_date,
	date_part('year', age(current_date, c.birth_date))::integer as age,
	c.city,
	c.language,
	c.created_at,
	coalesce(m.total_orders, 0) as total_orders,
	coalesce(m.total_spent, 0)::numeric(12, 2) as total_spent,
	coalesce(m.avg_order_value, 0)::numeric(12, 2) as avg_order_value,
	m.last_order_at,
	m.last_seen_at,
	(current_date - m.last_order_at::date) as days_since_last_order,
	coalesce(sms.status = 'opt_in', false) as sms_opt_in,
	coalesce(email.status = 'opt_in', false) as email_opt_in,
	sent.last_sms_at,
	sent.last_email_at,
	exists (select 1 from suppressions sp where sp.channel = 'sms' and sp.address = c.phone) as sms_suppressed,
	exists (select 1 from suppressions sp where sp.channel = 'email' and sp.address = c.email) as email_suppressed
from customers c
left join customer_metrics m on m.customer_id = c.id
left join customer_consents sms on sms.customer_id = c.id and sms.channel = 'sms'
left join customer_consents email on email.customer_id = c.id and email.channel = 'email'
left join lateral (
	select
		max(msg.sent_at) filter (where msg.channel = 'sms') as last_sms_at,
		max(msg.sent_at) filter (where msg.channel = 'email') as last_email_at
	from messages msg
	where msg.customer_id = c.id and msg.sent_at is not null
) sent on true`

// campaign_stats gains skipped: messages dropped at send time.
const campaignStatsViewWithSkipped = `
create or replace view campaign_stats as
select
	c.id as campaign_id,
	coalesce(m.total, 0) as total_messages,
	coalesce(m.queued, 0) as queued,
	coalesce(m.sent, 0) as sent,
	coalesce(m.failed, 0) as failed,
	coalesce(e.delivered, 0) as delivered,
	coalesce(e.opened, 0) as opened,
	coalesce(e.clicked, 0) as clicked,
	coalesce(e.converted, 0) as converted,
	coalesce(e.unsubscribed, 0) as unsubscribed,
	coalesce(m.skipped, 0) as skipped
from campaigns c
left join (
	select
		campaign_id,
		count(*) as total,
		count(*) filter (where status = 'queued') as queued,
		count(*) filter (where status in ('sent', 'delivered')) as sent,
		count(*) filter (where status = 'failed') as failed,
		count(*) filter (where status = 'skipped') as skipped
	from messages
	group by campaign_id
) m on m.campaign_id = c.id
left join (
	select
		msg.campaign_id,
		count(distinct me.message_id) filter (where me.type = 'delivered') as delivered,
		count(distinct me.message_id) filter (where me.type = 'opened') as opened,
		count(distinct me.message_id) filter (where me.type = 'clicked') as clicked,
		count(distinct me.message_id) filter (where me.type = 'converted') as converted,
		count(distinct me.message_id) filter (where me.type = 'unsubscribed') as unsubscribed
	from message_events me
	join messages msg on msg.id = me.message_id
	group by msg.campaign_id
) e on e.campaign_id = c.id`
