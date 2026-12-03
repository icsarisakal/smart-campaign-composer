package migrations

import "context"

// Views are redefined with "create or replace view" in a later migration when they change.
func createReportingViews(ctx context.Context) error {
	return execAll(ctx, customerSegmentView, campaignStatsView)
}

// v_customer_segment flattens a customer, their metrics and consents into the one row the
// segment engine filters on (CustomerSegmentViewDTO). Event conditions query
// customer_events directly.
const customerSegmentView = `
create view v_customer_segment as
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
	sent.last_email_at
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

// campaign_stats counts each campaign's messages by status and, from message_events, the
// distinct messages that reached each engagement step.
const campaignStatsView = `
create view campaign_stats as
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
	coalesce(e.unsubscribed, 0) as unsubscribed
from campaigns c
left join (
	select
		campaign_id,
		count(*) as total,
		count(*) filter (where status = 'queued') as queued,
		count(*) filter (where status in ('sent', 'delivered')) as sent,
		count(*) filter (where status = 'failed') as failed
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
