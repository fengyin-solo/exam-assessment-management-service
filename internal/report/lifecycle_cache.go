package report

type LifecycleCache struct{ closed bool }

func NewLifecycleCache() *LifecycleCache   { return &LifecycleCache{} }
func (c *LifecycleCache) Close()           { c.closed = true }
func (c *LifecycleCache) Closed() bool     { return c.closed }
func (c *LifecycleCache) Pending() bool    { return !c.closed }
func (c *LifecycleCache) Snapshot() string { return "closed" }
