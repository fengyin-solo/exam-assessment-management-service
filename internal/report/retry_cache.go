package report

type RetryCache struct{ saved bool }

func NewRetryCache() *RetryCache    { return &RetryCache{} }
func (c *RetryCache) Save()         { c.saved = true }
func (c *RetryCache) Saved() bool   { return c.saved }
func (c *RetryCache) Pending() bool { return !c.saved }
func (c *RetryCache) State() string {
	if c.saved {
		return "saved"
	}
	return "pending"
}
