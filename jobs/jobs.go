package jobs

import (
	"app/delivery"
	"app/sending"
)

var All = []any{
	RefreshCustomerMetrics{},
	sending.SendChunk{},
	delivery.SimulateEvents{},
}
