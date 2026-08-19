# Bug

读取缓存时暴露了内部答题切片，调用方改动读取结果会污染缓存。

# Trigger

写入答案，读取并修改返回的切片，再读取相同缓存。

# Error

`cached answers = [X B], want [A B]`
