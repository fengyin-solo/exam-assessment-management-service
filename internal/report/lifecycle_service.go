package report

func CloseLifecycle(c *LifecycleCache, x *LifecycleExporter) { x.Stop(); <-x.Wait(); c.Close() }
func LifecycleReady(c *LifecycleCache) bool                  { return c.Pending() }
func LifecycleLabel(c *LifecycleCache) string {
	if c.Closed() {
		return "closed"
	}
	return "active"
}
