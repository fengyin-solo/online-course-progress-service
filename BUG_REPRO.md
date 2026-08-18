# BUG_REPRO

## Bug 是什么
重复学生邮箱、报名、学习进度、评价没有返回冲突。

## 如何触发
运行 store 和 service 的重复创建测试。

## 错误信息
duplicate enrollment = <nil>, want ErrConflict
