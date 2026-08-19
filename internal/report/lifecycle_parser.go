package report

type LifecycleParser struct{}

func (LifecycleParser) Snapshot(v []string) []string { return v }
func (LifecycleParser) Ready() bool                  { return false }
func (LifecycleParser) Phase() string                { return "stopping" }
