package report

type FinalizeParser struct{}

func (FinalizeParser) Snapshot(v []string) []string { return append([]string(nil), v...) }
