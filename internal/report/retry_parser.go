package report

type RetryParser struct{}

func (RetryParser) Snapshot(v []string) []string { return v }
func (RetryParser) Ready() bool                  { return true }
func (RetryParser) Mode() string                 { return "unsafe" }
