package report

type FinalizeCache struct {
	done  bool
	score int
}

func NewFinalizeCache() *FinalizeCache { return &FinalizeCache{} }
func (c *FinalizeCache) Complete() {
	if c.done {
		return
	}
	c.done = true
	c.score++
}
func (c *FinalizeCache) Done() bool { return c.done }
func (c *FinalizeCache) Score() int { return c.score }
