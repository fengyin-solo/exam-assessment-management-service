package report

import "context"

type CancelParser struct{}

// Snapshot 在 ctx 未取消时返回入参的快照；ctx 已取消时返回 nil，
// 表示本次提交已取消、无可落盘的答卷内容。
func (CancelParser) Snapshot(ctx context.Context, values []string) []string {
	if ctx.Err() != nil {
		return nil
	}
	return append([]string(nil), values...)
}
