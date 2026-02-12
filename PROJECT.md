# Simili Bot - PR Support Contribution

## 目标
给 Simili Bot 添加 Pull Request 支持，响应 @steipete 的号召。

## 原 Tweet
https://x.com/steipete/status/2022054971165090069

## 当前状态
- 代码目前跳过 PR: `if issue.IsPullRequest() { continue }`
- 只处理 Issues

## 计划改动

### Phase 1: 基础 PR 支持
1. [x] 新增 `PullRequest` struct (pipeline.go) ✅
2. [x] 修改 index.go 处理 PR ✅
3. [x] 添加 PR embedding 逻辑 ✅

### Phase 2: PR 特定功能
4. [x] 相似 PR 检测 ✅
5. [x] PR 自动分类 ✅
6. [x] action.yml 添加 PR event ✅

### Phase 3: 测试和文档
7. [ ] 添加 PR 相关测试
8. [ ] 更新 README

## 参考文件
- `internal/core/pipeline/pipeline.go` - Issue struct 定义
- `internal/steps/similarity_*.go` - 相似性检测逻辑
- `cmd/simili/commands/index.go` - 跳过 PR 的地方

## 技术栈
- Go 1.23
- Qdrant (向量数据库)
- GitHub Actions
