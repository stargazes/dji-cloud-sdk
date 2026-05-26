# DJI Dock 3 SDK 发布脚本 (Windows PowerShell)
# 使用方法: .\scripts\publish.ps1 -GitHubUsername "your-username"

param(
    [Parameter(Mandatory=$true)]
    [string]$GitHubUsername
)

$RepoName = "dji-dock3-sdk"

Write-Host "==========================================" -ForegroundColor Cyan
Write-Host "DJI Dock 3 SDK 发布脚本" -ForegroundColor Cyan
Write-Host "==========================================" -ForegroundColor Cyan
Write-Host "GitHub用户名: $GitHubUsername"
Write-Host "仓库名称: $RepoName"
Write-Host ""

# 1. 更新所有文件中的用户名
Write-Host "步骤 1/6: 更新仓库链接..." -ForegroundColor Yellow

$files = Get-ChildItem -Recurse -Include *.md,*.go,go.mod | 
    Where-Object { $_.FullName -notmatch '\.git|\.idea' }

foreach ($file in $files) {
    $content = Get-Content $file.FullName -Raw
    $content = $content -replace 'yourusername', $GitHubUsername
    Set-Content $file.FullName -Value $content -NoNewline
}

Write-Host "✓ 仓库链接已更新" -ForegroundColor Green

# 2. 格式化Go代码
Write-Host ""
Write-Host "步骤 2/6: 格式化Go代码..." -ForegroundColor Yellow
go fmt ./...
Write-Host "✓ 代码格式化完成" -ForegroundColor Green

# 3. 运行go mod tidy
Write-Host ""
Write-Host "步骤 3/6: 整理依赖..." -ForegroundColor Yellow
go mod tidy
Write-Host "✓ 依赖整理完成" -ForegroundColor Green

# 4. 初始化Git仓库（如果还没有）
Write-Host ""
Write-Host "步骤 4/6: 初始化Git仓库..." -ForegroundColor Yellow
if (-not (Test-Path ".git")) {
    git init
    Write-Host "✓ Git仓库已初始化" -ForegroundColor Green
} else {
    Write-Host "✓ Git仓库已存在" -ForegroundColor Green
}

# 5. 添加所有文件
Write-Host ""
Write-Host "步骤 5/6: 添加文件到Git..." -ForegroundColor Yellow
git add .
git status
Write-Host ""
$confirm = Read-Host "确认要提交这些文件吗? (y/n)"
if ($confirm -ne 'y') {
    Write-Host "已取消" -ForegroundColor Red
    exit
}

git commit -m "feat: 初始版本 - DJI Dock 3 SDK v1.0.0"
Write-Host "✓ 文件已提交" -ForegroundColor Green

# 6. 关联远程仓库
Write-Host ""
Write-Host "步骤 6/6: 关联远程仓库..." -ForegroundColor Yellow
$RemoteUrl = "https://github.com/$GitHubUsername/$RepoName.git"

$remotes = git remote
if ($remotes -contains "origin") {
    Write-Host "远程仓库已存在，更新URL..."
    git remote set-url origin $RemoteUrl
} else {
    git remote add origin $RemoteUrl
}

Write-Host "✓ 远程仓库已关联: $RemoteUrl" -ForegroundColor Green

# 推送到GitHub
Write-Host ""
Write-Host "==========================================" -ForegroundColor Cyan
Write-Host "准备推送到GitHub..." -ForegroundColor Cyan
Write-Host "==========================================" -ForegroundColor Cyan
Write-Host "远程仓库: $RemoteUrl"
Write-Host ""
Write-Host "请确保您已在GitHub上创建了仓库: $RepoName" -ForegroundColor Yellow
Write-Host ""
$push = Read-Host "现在推送到GitHub吗? (y/n)"
if ($push -eq 'y') {
    git branch -M main
    git push -u origin main
    Write-Host ""
    Write-Host "==========================================" -ForegroundColor Green
    Write-Host "✓ 发布成功!" -ForegroundColor Green
    Write-Host "==========================================" -ForegroundColor Green
    Write-Host "仓库地址: https://github.com/$GitHubUsername/$RepoName"
    Write-Host ""
    Write-Host "下一步:"
    Write-Host "1. 访问 https://github.com/$GitHubUsername/$RepoName"
    Write-Host "2. 添加仓库描述和Topics"
    Write-Host "3. 创建第一个Release (v1.0.0)"
    Write-Host ""
} else {
    Write-Host ""
    Write-Host "已取消推送。您可以稍后手动推送:" -ForegroundColor Yellow
    Write-Host "  git branch -M main"
    Write-Host "  git push -u origin main"
}
