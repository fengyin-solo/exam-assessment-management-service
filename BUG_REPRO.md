# Bug

异步导出队列直接保存了仍可变的输入切片，调用方复用底层数组后，队列里的旧任务读到了新答案。

# Trigger

Follow the two-step submission flow described in the task and inspect the result.

# Error

The first result changes or the completion signal is missing.
