package report

func SaveAfterRetry(c *RetryCache, x *RetryExporter) error { c.Save(); return x.Publish() }
func RetryState(c *RetryCache) string                      { return "unknown" }
