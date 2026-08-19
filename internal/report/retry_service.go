package report

import "errors"

// SaveAfterRetry publishes before persisting to the cache, so a temporary
// export failure never leaves a half-finished result behind. It retries once
// on ErrRetryable and only marks the cache saved once the export succeeds.
func SaveAfterRetry(c *RetryCache, x *RetryExporter) error {
	var err error
	for attempt := 0; attempt < 2; attempt++ {
		if err = x.Publish(); err == nil {
			c.Save()
			return nil
		}
		if !errors.Is(err, ErrRetryable) {
			break
		}
	}
	return err
}

// RetryState reports the cache's publish state: "pending" until the export
// has succeeded, then "saved".
func RetryState(c *RetryCache) string { return c.State() }
