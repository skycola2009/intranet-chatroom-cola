# 一键构建单 EXE：先构建前端，再编译 Go（将前端产物嵌入）
# 用法：在项目根目录执行  pwsh -File scripts\build.ps1
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot

# 1. 构建前端
Write-Host "==> [1/2] 构建前端..." -ForegroundColor Cyan
Set-Location "$root\frontend"
if (-not (Test-Path "node_modules")) {
  pnpm install --frozen-lockfile
}
pnpm build
if ($LASTEXITCODE -ne 0) { throw "前端构建失败" }

# 恢复占位文件（pnpm build 的 emptyOutDir 会清空 web/dist，保留 .gitkeep 供 git 跟踪）
$gitkeep = Join-Path $root "web\dist\.gitkeep"
if (-not (Test-Path $gitkeep)) {
  New-Item -ItemType File -Path $gitkeep -Force | Out-Null
}

# 2. 编译 Go（嵌入前端产物）
Write-Host "==> [2/2] 编译 Go 单文件..." -ForegroundColor Cyan
Set-Location $root
$go = "$env:USERPROFILE\sdk\go1.20.14\bin\go.exe"
if (-not (Test-Path $go)) { $go = "go" }
$env:GOPROXY = "https://goproxy.cn,direct"
$env:CGO_ENABLED = "0"
& $go build -trimpath -ldflags "-s -w" -o chatroom.exe ./cmd/server
if ($LASTEXITCODE -ne 0) { throw "Go 编译失败" }

$exe = Join-Path $root "chatroom.exe"
Write-Host "==> 构建完成: $exe" -ForegroundColor Green
Write-Host "==> 运行方式: 双击 chatroom.exe，浏览器访问 http://<本机IP>:8080" -ForegroundColor Green
