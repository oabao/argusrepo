# argusrepo — 智鉴 Argus 代码评审测试仓库

用于「智鉴 Argus」AI 代码评审平台的**测试基准仓库**。

- 代码来源：pick 自 [uber-go/zap](https://github.com/uber-go/zap)（Go 高性能日志库，MIT License）的核心包
- 内容：`zapcore`（21 文件）、顶层核心 API（logger/sugar/field/level/config 等）、`buffer`、`internal`
- 规模：约 8000 行核心代码，适合做 AI 代码评审真机验证（不大不小，控成本）

## 分支约定
- `main` —— 基线
- `feature/*` —— 待评审的变更分支（评审对象 = `main..feature/*` 的 diff）

## 关联知识库
配套设计文档见 [arguskn](https://github.com/oabao/arguskn) 仓库。
