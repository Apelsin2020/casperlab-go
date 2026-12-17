$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
$env:CGO_ENABLED = '0'
$checksums = foreach ($target in 'windows/amd64','linux/amd64','linux/arm64','darwin/amd64','darwin/arm64') {
    $env:GOOS, $env:GOARCH = $target.Split('/')
    $name = "casperlab-$env:GOOS-$env:GOARCH"
    if ($env:GOOS -eq 'windows') { $name += '.exe' }
    go build -buildvcs=false -trimpath -ldflags="-s -w" -o "dist/$name" ./cmd/casperlab
    if ($LASTEXITCODE) { throw "Build failed for $target" }
    $hash = (Get-FileHash -Algorithm SHA256 "dist/$name").Hash.ToLowerInvariant()
    "$hash  $name"
}
$checksums | Set-Content -Encoding ascii dist/SHA256SUMS
