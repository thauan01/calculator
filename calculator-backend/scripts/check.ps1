[CmdletBinding()]
param(
    [ValidateSet('lint', 'test', 'build', 'check')]
    [string]$Target = 'check'
)

$ErrorActionPreference = 'Stop'
Set-Location (Split-Path -Parent $PSScriptRoot)

function Invoke-Step {
    param([string]$Name, [scriptblock]$Command)
    Write-Host "==> $Name" -ForegroundColor Cyan
    & $Command
    if ($LASTEXITCODE -ne 0) {
        throw "step failed: $Name (exit code $LASTEXITCODE)"
    }
}

function Invoke-Lint {
    Write-Host '==> gofmt -l .' -ForegroundColor Cyan
    $unformatted = gofmt -l .
    if ($unformatted) {
        $unformatted | ForEach-Object { Write-Host $_ }
        throw 'gofmt: files need formatting'
    }
    Invoke-Step 'go vet ./...' { go vet ./... }
    Invoke-Step 'golangci-lint run' { golangci-lint run }
}

function Invoke-Test {
    # Quoted: Windows PowerShell 5.1 splits unquoted -flag=name.ext arguments at the dot.
    # -coverpkg attributes coverage to internal/ even though tests live in separate tests/ packages.
    Invoke-Step 'go test -race -coverprofile=coverage.out -coverpkg=./internal/... ./...' { go test -race '-coverprofile=coverage.out' '-coverpkg=./internal/...' ./... }
    if (Test-Path coverage.out) {
        Invoke-Step 'go tool cover -func=coverage.out' { go tool cover '-func=coverage.out' }
    }
}

function Invoke-Build {
    New-Item -ItemType Directory -Force -Path bin | Out-Null
    Invoke-Step 'go build -o bin/server.exe ./cmd/server' { go build -o bin/server.exe ./cmd/server }
}

switch ($Target) {
    'lint' { Invoke-Lint }
    'test' { Invoke-Test }
    'build' { Invoke-Build }
    'check' {
        Invoke-Lint
        Invoke-Test
        Invoke-Step 'govulncheck ./...' { govulncheck ./... }
    }
}

Write-Host "OK: $Target" -ForegroundColor Green
