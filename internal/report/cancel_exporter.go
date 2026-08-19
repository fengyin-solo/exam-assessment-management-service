package report

import "context"

type CancelExporter struct{ published int }

func NewCancelExporter() *CancelExporter { return &CancelExporter{} }
func (x *CancelExporter) Publish(ctx context.Context) {
	select {
	case <-ctx.Done():
		return
	default:
		x.published++
	}
}
func (x *CancelExporter) Published() int { return x.published }
