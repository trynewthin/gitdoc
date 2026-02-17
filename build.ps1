# Build gitdoc for all platforms
# Produces ready-to-deploy skill directories under dist/
#
# Output structure:
#   dist/
#   ├── windows/gitdoc/
#   │   ├── SKILL.md
#   │   └── gitdoc.exe
#   ├── linux/gitdoc/
#   │   ├── SKILL.md
#   │   └── gitdoc
#   ├── darwin/gitdoc/
#   │   ├── SKILL.md
#   │   └── gitdoc
#   └── darwin-arm64/gitdoc/
#       ├── SKILL.md
#       └── gitdoc
#
# Each platform directory is a complete, self-contained skill folder.
# Copy the matching platform folder to your IDE's skill directory to use.

param(
    [string]$Version = "0.1.0"
)

$DistDir = "dist"
$SkillName = "gitdoc"

# Clean previous build
if (Test-Path $DistDir) {
    Remove-Item -Recurse -Force $DistDir
}

Write-Host "Building gitdoc v$Version..." -ForegroundColor Cyan
Write-Host ""

# Define targets
$targets = @(
    @{ GOOS = "windows"; GOARCH = "amd64"; Bin = "gitdoc.exe"; Dir = "windows" },
    @{ GOOS = "linux";   GOARCH = "amd64"; Bin = "gitdoc";     Dir = "linux" },
    @{ GOOS = "darwin";  GOARCH = "amd64"; Bin = "gitdoc";     Dir = "darwin" },
    @{ GOOS = "darwin";  GOARCH = "arm64"; Bin = "gitdoc";     Dir = "darwin-arm64" }
)

foreach ($t in $targets) {
    $skillDir = Join-Path $DistDir "$($t.Dir)/$SkillName"
    $binPath = Join-Path $skillDir $t.Bin

    Write-Host "  -> $($t.Dir) ($($t.GOOS)/$($t.GOARCH))" -ForegroundColor Green

    # Create skill directory
    New-Item -ItemType Directory -Path $skillDir -Force | Out-Null

    # Build binary
    $env:GOOS = $t.GOOS
    $env:GOARCH = $t.GOARCH
    go build -ldflags="-s -w" -o $binPath .
    if ($LASTEXITCODE -ne 0) {
        Write-Host "  FAILED: $($t.Dir)" -ForegroundColor Red
        continue
    }

    # Copy SKILL.md
    Copy-Item "SKILL.md" -Destination $skillDir
}

# Reset env
Remove-Item Env:GOOS -ErrorAction SilentlyContinue
Remove-Item Env:GOARCH -ErrorAction SilentlyContinue

Write-Host ""
Write-Host "Done! Skill packages:" -ForegroundColor Cyan
Get-ChildItem -Path $DistDir -Recurse -File | ForEach-Object {
    $rel = $_.FullName.Replace((Resolve-Path $DistDir).Path + "\", "")
    $size = if ($_.Length -gt 1KB) { "$([math]::Round($_.Length/1KB))KB" } else { "$($_.Length)B" }
    Write-Host "  $rel ($size)"
}

Write-Host ""
Write-Host "Deploy: Copy dist/<platform>/gitdoc/ to your IDE's skill directory." -ForegroundColor Yellow
