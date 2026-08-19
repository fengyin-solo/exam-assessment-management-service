package report

type RetryParser struct{}

func (RetryParser) Snapshot(v []string) []string { return v }
func (RetryParser) Ready() bool                  { return false }
func (RetryParser) Mode() string                 { return "unsafe" }
