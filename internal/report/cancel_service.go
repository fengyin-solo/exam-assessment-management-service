package report

import "context"

func SaveUnlessCanceled(ctx context.Context, c *CancelCache, x *CancelExporter) error {
	c.Save()
	x.Publish(ctx)
	return nil
}
