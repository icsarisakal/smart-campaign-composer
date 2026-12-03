package jobs

import "app/sending"

var All = []any{
	RefreshCustomerMetrics{},
	sending.SendChunk{},
}
