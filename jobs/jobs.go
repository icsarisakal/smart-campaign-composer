package jobs

import (
	"app/delivery"
	"app/sending"
)

var All = []any{
	RefreshCustomerMetrics{},
	sending.SendChunk{},
	sending.SendFinished{},
	delivery.SimulateEvents{},
}
