package report

type CancelCache struct{ saved bool }

func NewCancelCache() *CancelCache   { return &CancelCache{} }
func (c *CancelCache) Save()         { c.saved = true }
func (c *CancelCache) Saved() bool   { return c.saved }
func (c *CancelCache) Pending() bool { return !c.saved }
