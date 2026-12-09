//go:build windows && amd64

package main

import (
	"github.com/jonasgeiler/gotoolbox"
)

const (
	ArtifactCacheName         = "golangci-lint-v" + Version + "-windows-amd64"
	ArtifactDownloadURL       = "https://github.com/golangci/golangci-lint/releases/download/v2.16.0/golangci-lint-" + Version + "-windows-amd64.zip"
	ArtifactSHA256Digest      = "56481aba18cd0c47d93598c85e369090375e83c0ee1da0b4e08f381d6cec8219"
	ArtifactArchiveFormat     = gotoolbox.ZipArchive
	ArtifactInArchiveFilePath = "golangci-lint-" + Version + "-windows-amd64/golangci-lint.exe"
)
