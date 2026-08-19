package report

import "context"

type CancelExporter struct{ published int }

func NewCancelExporter() *CancelExporter          { return &CancelExporter{} }
func (x *CancelExporter) Publish(context.Context) { x.published++ }
func (x *CancelExporter) Published() int          { return x.published }
