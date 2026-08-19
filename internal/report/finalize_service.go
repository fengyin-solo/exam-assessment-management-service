package report

func FinalizeSubmission(c *FinalizeCache, x *FinalizeExporter) {
	if c.Done() {
		return
	}
	c.Complete()
	x.Notify()
}
