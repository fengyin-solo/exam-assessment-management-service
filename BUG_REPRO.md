# Bug

解析器把调用方的可变切片原样返回，之后的缓存和导出继续持有同一底层数组，复用输入时旧结果被覆盖。

# Trigger

Follow the two-step submission flow described in the task and inspect the result.

# Error

The first result changes or the completion signal is missing.
