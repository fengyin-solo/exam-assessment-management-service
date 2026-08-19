package report

import "context"

type CancelCache struct{ saved bool }

func NewCancelCache() *CancelCache   { return &CancelCache{} }
func (c *CancelCache) Save(ctx context.Context) bool {
	if err := ctx.Err(); err != nil {
		return false
	}
	c.saved = true
	return true
}
func (c *CancelCache) Saved() bool   { return c.saved }
func (c *CancelCache) Pending() bool { return !c.saved }
