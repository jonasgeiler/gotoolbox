//go:build linux && mips64

package main

import (
	"github.com/jonasgeiler/gotoolbox"
)

const (
	ArtifactCacheName         = "golangci-lint-v" + Version + "-linux-mips64"
	ArtifactDownloadURL       = "https://github.com/golangci/golangci-lint/releases/download/v2.16.0/golangci-lint-" + Version + "-linux-mips64.tar.gz"
	ArtifactSHA256Digest      = "ea9b7083e89f03b096015ad8b97877e8e1d02af2a1e7f2e3bfdc2ebea7d850f7"
	ArtifactArchiveFormat     = gotoolbox.TarGzipArchive
	ArtifactInArchiveFilePath = "golangci-lint-" + Version + "-linux-mips64/golangci-lint"
)
