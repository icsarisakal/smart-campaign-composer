package jobs

import (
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
}
