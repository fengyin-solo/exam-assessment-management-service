# Bug

完成状态、成绩写入和通知发送没有组成一次幂等状态转换，重复请求会再次执行后续副作用。

# Trigger

Follow the two-step submission flow described in the task and inspect the result.

# Error

The first result changes or the completion signal is missing.
