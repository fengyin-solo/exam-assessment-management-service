package report

import "context"

func SaveUnlessCanceled(ctx context.Context, c *CancelCache, x *CancelExporter) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c.Save()
	x.Publish(ctx)
	return ctx.Err()
}
