package report

func SaveAfterRetry(c *RetryCache, x *RetryExporter) error {
	if err := x.Publish(); err != nil {
		if err = x.Publish(); err != nil {
			return err
		}
	}
	c.Save()
	return nil
}
func RetryState(c *RetryCache) string { return c.State() }
