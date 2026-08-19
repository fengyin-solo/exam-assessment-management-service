# Bug

请求取消没有贯穿解析、缓存和导出三个边界，生命周期结束后仍执行了写入和发布副作用。

# Trigger

Follow the two-step submission flow described in the task and inspect the result.

# Error

The first result changes or the completion signal is missing.
