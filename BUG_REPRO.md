# Bug

任务通道、后台循环和输出通道没有共享一个完整的关闭顺序，停止后消费者既收不到结束信号，也无法确认后台工作已经退出。

# Trigger

Follow the two-step submission flow described in the task and inspect the result.

# Error

The first result changes or the completion signal is missing.
