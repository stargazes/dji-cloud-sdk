# GitHub 发布指南

本指南将帮助您将 DJI Dock 3 SDK 发布到 GitHub。

## 📋 发布前检查清单

### 1. 需要上传的文件

#### ✅ 核心代码文件
```
├── client.go           # 客户端核心
├── types.go            # 类型定义
├── utils.go            # 工具函数
├── device.go           # 设备管理
├── wayline.go          # 航线管理
├── live.go             # 直播功能
├── media.go            # 媒体管理
├── hms.go              # HMS管理
├── firmware.go         # 固件升级
├── remote_log.go       # 远程日志
├── config.go           # 配置管理
├── drc.go              # 指令飞行
├── fly_region.go       # 自定义飞行区
└── remote_ctrl.go      # 远程控制
```

#### ✅ 配置文件
```
├── go.mod              # Go模块定义
├── go.sum              # 依赖校验（如果有）
├── .gitignore          # Git忽略文件
└── LICENSE             # 许可证
```

#### ✅ 文档文件
```
├── README.md           # 项目说明
├── CONTRIBUTING.md     # 贡献指南
├── CHANGELOG.md        # 更新日志
└── docs/
    ├── GUIDE.md        # 使用指南
    ├── API.md          # API文档
    ├── DEPLOYMENT.md   # 部署指南
    ├── ARCHITECTURE.md # 架构说明
    └── GITHUB_GUIDE.md # 本文件
```

#### ✅ 示例代码
```
└── examples/
    ├── basic/          # 基础示例
    ├── wayline/        # 航线示例
    ├── live/           # 直播示例
    └── remote_control/ # 远程控制示例
```

### 2. 不需要上传的文件

#### ❌ IDE配置文件
```
.idea/                  # IntelliJ IDEA配置
.vscode/                # VS Code配置
*.iml                   # IntelliJ模块文件
```

#### ❌ 编译产物
```
*.exe                   # Windows可执行文件
*.so                    # Linux动态库
*.dylib                 # macOS动态库
bin/                    # 编译输出目录
dist/                   # 发布目录
```

#### ❌ 临时文件
```
*.log                   # 日志文件
tmp/                    # 临时目录
*.env                   # 环境变量文件
config.yaml             # 配置文件（可能包含敏感信息）
```

## 🚀 发布步骤

### 步骤1: 初始化Git仓库

```bash
# 进入项目目录
cd dji-dock3-sdk

# 初始化Git仓库
git init

# 添加所有文件
git add .

# 查看将要提交的文件
git status

# 首次提交
git commit -m "feat: 初始版本 - DJI Dock 3 SDK v1.0.0"
```

### 步骤2: 在GitHub创建仓库

1. 登录 [GitHub](https://github.com)
2. 点击右上角的 "+" -> "New repository"
3. 填写仓库信息：
   - **Repository name**: `dji-dock3-sdk`
   - **Description**: `DJI Dock 3 Cloud API SDK for Go - 大疆机场上云API的Go语言SDK`
   - **Public/Private**: 选择 Public（公开）或 Private（私有）
   - **不要**勾选 "Initialize this repository with a README"（我们已经有了）
4. 点击 "Create repository"

### 步骤3: 关联远程仓库并推送

```bash
# 关联远程仓库（替换为您的GitHub用户名）
git remote add origin https://gitee.com/stargazes/dji-cloud-sdk.git.git

# 推送到GitHub
git branch -M main
git push -u origin main
```

### 步骤4: 更新README中的链接

在 `README.md` 中，将所有的 `gitee.com/stargazes/dji-cloud-sdk.git` 替换为您的实际仓库地址。

```bash
# 使用sed命令批量替换（Linux/Mac）
sed -i 's/yourusername/your-actual-username/g' README.md
sed -i 's/yourusername/your-actual-username/g' docs/*.md
sed -i 's/yourusername/your-actual-username/g' examples/**/main.go

# Windows PowerShell
(Get-Content README.md) -replace 'yourusername', 'your-actual-username' | Set-Content README.md
```

### 步骤5: 更新go.mod

```bash
# 更新模块路径
# 编辑 go.mod 文件，将第一行改为：
# module github.com/your-actual-username/dji-dock3-sdk

# 提交更改
git add .
git commit -m "docs: 更新仓库链接"
git push
```

### 步骤6: 创建第一个Release

1. 在GitHub仓库页面，点击 "Releases" -> "Create a new release"
2. 填写信息：
   - **Tag version**: `v1.0.0`
   - **Release title**: `v1.0.0 - 首次发布`
   - **Description**: 
     ```markdown
     ## 🎉 首次发布
     
     ### 主要功能
     - ✅ 完整的MQTT客户端实现
     - ✅ 设备管理（OSD/State数据订阅）
     - ✅ 航线任务管理（下发/执行/暂停/恢复）
     - ✅ 直播功能（RTMP/GB28181/WebRTC）
     - ✅ HMS健康管理
     - ✅ 固件升级
     - ✅ 远程控制
     - ✅ 完整的中文文档
     - ✅ 4个示例程序
     
     ### 安装
     ```bash
     go get github.com/your-actual-username/dji-dock3-sdk@v1.0.0
     ```
     
     ### 文档
     - [使用指南](docs/GUIDE.md)
     - [API文档](docs/API.md)
     - [部署指南](docs/DEPLOYMENT.md)
     ```
3. 点击 "Publish release"

## 📝 后续维护

### 日常开发流程

```bash
# 创建新分支
git checkout -b feature/new-feature

# 开发并提交
git add .
git commit -m "feat: 添加新功能"

# 推送到GitHub
git push origin feature/new-feature

# 在GitHub上创建Pull Request
# 合并后删除分支
git checkout main
git pull
git branch -d feature/new-feature
```

### 发布新版本

```bash
# 更新CHANGELOG.md
# 提交更改
git add CHANGELOG.md
git commit -m "chore: 准备发布 v1.1.0"

# 创建标签
git tag -a v1.1.0 -m "Release v1.1.0"

# 推送标签
git push origin v1.1.0

# 在GitHub上创建新的Release
```

## 🎨 美化GitHub仓库

### 1. 添加徽章（Badges）

在 `README.md` 顶部添加：

```markdown
# DJI Dock 3 Cloud API SDK for Go

[![Go Version](https://img.shields.io/github/go-mod/go-version/yourusername/dji-dock3-sdk)](https://golang.org/)
[![License](https://img.shields.io/github/license/yourusername/dji-dock3-sdk)](LICENSE)
[![Release](https://img.shields.io/github/v/release/yourusername/dji-dock3-sdk)](https://gitee.com/stargazes/dji-cloud-sdk.git/releases)
[![Go Report Card](https://goreportcard.com/badge/gitee.com/stargazes/dji-cloud-sdk.git)](https://goreportcard.com/report/gitee.com/stargazes/dji-cloud-sdk.git)
```

### 2. 添加Topics

在GitHub仓库页面，点击设置图标，添加以下topics：
- `dji`
- `drone`
- `mqtt`
- `iot`
- `golang`
- `sdk`
- `dji-dock`
- `cloud-api`

### 3. 设置仓库描述

在仓库设置中添加：
```
DJI Dock 3 Cloud API SDK for Go - 大疆机场上云API的Go语言SDK，支持设备管理、航线任务、直播等功能
```

### 4. 添加网站链接

如果您有文档网站，在仓库设置中添加网站链接。

## 📊 GitHub Actions（可选）

创建 `.github/workflows/test.yml` 自动运行测试：

```yaml
name: Test

on:
  push:
    branches: [ main ]
  pull_request:
    branches: [ main ]

jobs:
  test:
    runs-on: ubuntu-latest
    strategy:
      matrix:
        go-version: [1.20, 1.21]
    
    steps:
    - uses: actions/checkout@v3
    
    - name: Set up Go
      uses: actions/setup-go@v4
      with:
        go-version: ${{ matrix.go-version }}
    
    - name: Build
      run: go build -v ./...
    
    - name: Test
      run: go test -v ./...
```

## 🔒 安全建议

### 1. 不要提交敏感信息

确保 `.gitignore` 包含：
```
*.env
config.yaml
config.json
*.key
*.pem
```

### 2. 使用GitHub Secrets

如果需要在CI/CD中使用敏感信息，使用GitHub Secrets：
1. 仓库设置 -> Secrets and variables -> Actions
2. 添加需要的secrets

### 3. 启用安全功能

在仓库设置中启用：
- Dependabot alerts（依赖安全警告）
- Code scanning（代码扫描）
- Secret scanning（密钥扫描）

## 📞 获取帮助

如果在发布过程中遇到问题：

1. 查看 [GitHub文档](https://docs.github.com/)
2. 搜索相关问题
3. 在本仓库创建Issue

## ✅ 发布检查清单

发布前确认：

- [ ] 所有代码文件已添加
- [ ] 文档完整且链接正确
- [ ] 示例代码可以运行
- [ ] .gitignore 配置正确
- [ ] LICENSE 文件存在
- [ ] README.md 清晰易懂
- [ ] go.mod 模块路径正确
- [ ] 没有敏感信息
- [ ] 代码格式化（gofmt）
- [ ] 提交信息清晰

完成以上步骤后，您的SDK就成功发布到GitHub了！🎉
