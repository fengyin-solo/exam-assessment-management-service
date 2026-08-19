package report

import "context"

type CancelParser struct{}

func (CancelParser) Snapshot(context.Context, []string) []string { return []string{"A"} }
