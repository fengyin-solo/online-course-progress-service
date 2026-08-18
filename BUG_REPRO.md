# BUG_REPRO

## Bug 是什么
报名 active 到 cancelled 的状态转换失败。

## 如何触发
运行报名取消、取消后重报名和删课相关测试。

## 错误信息
CanTransitionEnrollment(active, cancelled) = false, want true
