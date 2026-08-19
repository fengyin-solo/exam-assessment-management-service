package report

import "context"

// SaveUnlessCanceled 在 ctx 未取消时落盘缓存并发布到导出队列；
// ctx 已取消则直接返回取消原因，且不写缓存、不入队列，
// 避免被取消的提交仍残留在回查缓存与导出队列中。正常提交照常完成。
func SaveUnlessCanceled(ctx context.Context, c *CancelCache, x *CancelExporter) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c.Save()
	x.Publish(ctx)
	return nil
}
