# Bug

错误重试和缓存写入的先后顺序不一致，失败尝试先产生共享副作用，第二次尝试无法得到一次完整提交。

# Trigger

Follow the two-step submission flow described in the task and inspect the result.

# Error

The first result changes or the completion signal is missing.
