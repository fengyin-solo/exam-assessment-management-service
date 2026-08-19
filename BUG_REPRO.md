# Bug

保存入口把外部切片同时交给解析、缓存和队列，跨层没有建立独立快照，调用方后续写入因此污染了已保存记录。

# Trigger

Follow the two-step submission flow described in the task and inspect the result.

# Error

The first result changes or the completion signal is missing.
