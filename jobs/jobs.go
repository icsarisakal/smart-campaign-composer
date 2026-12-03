package jobs

import (
	"app/activity"
	"app/delivery"
	"app/insights"
	"app/sending"
)

var All = []any{
	RefreshCustomerMetrics{},
	sending.SendChunk{},
	sending.SendFinished{},
	delivery.SimulateEvents{},
	insights.SummarizeCampaign{},
	activity.CreatePartitions{},
}
