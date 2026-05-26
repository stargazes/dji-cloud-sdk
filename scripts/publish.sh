#!/bin/bash

# DJI Dock 3 SDK 发布脚本
# 使用方法: ./scripts/publish.sh <github-username>

set -e

# 检查参数
if [ -z "$1" ]; then
    echo "错误: 请提供GitHub用户名"
    echo "使用方法: ./scripts/publish.sh <github-username>"
    exit 1
fi

GITHUB_USERNAME=$1
REPO_NAME="dji-dock3-sdk"

echo "=========================================="
echo "DJI Dock 3 SDK 发布脚本"
echo "=========================================="
echo "GitHub用户名: $GITHUB_USERNAME"
echo "仓库名称: $REPO_NAME"
echo ""

# 1. 更新所有文件中的用户名
echo "步骤 1/6: 更新仓库链接..."
find . -type f \( -name "*.md" -o -name "*.go" -o -name "go.mod" \) \
    -not -path "./.git/*" \
    -not -path "./.idea/*" \
    -exec sed -i.bak "s/yourusername/$GITHUB_USERNAME/g" {} \;

# 删除备份文件
find . -name "*.bak" -delete

echo "✓ 仓库链接已更新"

# 2. 格式化Go代码
echo ""
echo "步骤 2/6: 格式化Go代码..."
go fmt ./...
echo "✓ 代码格式化完成"

# 3. 运行go mod tidy
echo ""
echo "步骤 3/6: 整理依赖..."
go mod tidy
echo "✓ 依赖整理完成"

# 4. 初始化Git仓库（如果还没有）
echo ""
echo "步骤 4/6: 初始化Git仓库..."
if [ ! -d ".git" ]; then
    git init
    echo "✓ Git仓库已初始化"
else
    echo "✓ Git仓库已存在"
fi

# 5. 添加所有文件
echo ""
echo "步骤 5/6: 添加文件到Git..."
git add .
git status
echo ""
read -p "确认要提交这些文件吗? (y/n) " -n 1 -r
echo
if [[ ! $REPLY =~ ^[Yy]$ ]]; then
    echo "已取消"
    exit 1
fi

git commit -m "feat: 初始版本 - DJI Dock 3 SDK v1.0.0"
echo "✓ 文件已提交"

# 6. 关联远程仓库
echo ""
echo "步骤 6/6: 关联远程仓库..."
REMOTE_URL="https://github.com/$GITHUB_USERNAME/$REPO_NAME.git"

if git remote | grep -q "origin"; then
    echo "远程仓库已存在，更新URL..."
    git remote set-url origin $REMOTE_URL
else
    git remote add origin $REMOTE_URL
fi

echo "✓ 远程仓库已关联: $REMOTE_URL"

# 推送到GitHub
echo ""
echo "=========================================="
echo "准备推送到GitHub..."
echo "=========================================="
echo "远程仓库: $REMOTE_URL"
echo ""
echo "请确保您已在GitHub上创建了仓库: $REPO_NAME"
echo ""
read -p "现在推送到GitHub吗? (y/n) " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    git branch -M main
    git push -u origin main
    echo ""
    echo "=========================================="
    echo "✓ 发布成功!"
    echo "=========================================="
    echo "仓库地址: https://github.com/$GITHUB_USERNAME/$REPO_NAME"
    echo ""
    echo "下一步:"
    echo "1. 访问 https://github.com/$GITHUB_USERNAME/$REPO_NAME"
    echo "2. 添加仓库描述和Topics"
    echo "3. 创建第一个Release (v1.0.0)"
    echo ""
else
    echo ""
    echo "已取消推送。您可以稍后手动推送:"
    echo "  git branch -M main"
    echo "  git push -u origin main"
fi
