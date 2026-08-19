package report

type RetryParser struct{}

func (RetryParser) Snapshot(v []string) []string { return append([]string(nil), v...) }
func (RetryParser) Ready() bool                  { return true }
func (RetryParser) Mode() string                 { return "snapshot" }
