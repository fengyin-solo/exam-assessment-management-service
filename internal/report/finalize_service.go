package report

func FinalizeSubmission(c *FinalizeCache, x *FinalizeExporter) { c.Complete(); x.Notify() }
