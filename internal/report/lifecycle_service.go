package report

func CloseLifecycle(c *LifecycleCache, x *LifecycleExporter) { x.Stop(); <-x.Wait(); c.Close() }
func LifecycleReady(c *LifecycleCache) bool                  { return !c.Closed() }
func LifecycleLabel(c *LifecycleCache) string                { return "active" }
