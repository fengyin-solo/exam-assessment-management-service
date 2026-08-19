package report

type LifecycleParser struct{}

func (LifecycleParser) Snapshot(v []string) []string { return append([]string(nil), v...) }
func (LifecycleParser) Ready() bool                  { return true }
func (LifecycleParser) Phase() string                { return "ready" }
