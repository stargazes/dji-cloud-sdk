# 贡献指南

感谢您对 DJI Dock 3 SDK 的关注！我们欢迎任何形式的贡献。

## 如何贡献

### 报告问题

如果您发现了bug或有功能建议，请：

1. 在 [Issues](https://gitee.com/stargazes/dji-cloud-sdk.git/issues) 中搜索是否已有相关问题
2. 如果没有，创建新的Issue，并提供：
   - 清晰的标题和描述
   - 复现步骤（如果是bug）
   - 期望的行为
   - 实际的行为
   - 环境信息（Go版本、操作系统等）

### 提交代码

1. Fork 本仓库
2. 创建您的特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交您的更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 开启一个 Pull Request

### 代码规范

- 遵循 Go 语言官方代码规范
- 使用 `gofmt` 格式化代码
- 添加必要的注释
- 为新功能添加测试
- 更新相关文档

### 提交信息规范

使用清晰的提交信息：

```
feat: 添加新功能
fix: 修复bug
docs: 更新文档
style: 代码格式调整
refactor: 代码重构
test: 添加测试
chore: 构建过程或辅助工具的变动
```

## 开发环境设置

```bash
# 克隆仓库
git clone https://gitee.com/stargazes/dji-cloud-sdk.git.git
cd dji-dock3-sdk

# 安装依赖
go mod download

# 运行测试
go test ./...

# 运行示例
cd examples/basic
go run main.go
```

## 许可证

通过贡献代码，您同意您的贡献将在 MIT 许可证下发布。
