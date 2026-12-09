//go:build linux && riscv64

package main

import (
	"github.com/jonasgeiler/gotoolbox"
)

const (
	ArtifactCacheName         = "golangci-lint-v" + Version + "-linux-riscv64"
	ArtifactDownloadURL       = "https://github.com/golangci/golangci-lint/releases/download/v2.16.0/golangci-lint-" + Version + "-linux-riscv64.tar.gz"
	ArtifactSHA256Digest      = "132aad6182e3d565b64e07b3a7ce8c578dbba9a5a6f7cf4f8189ea4046f19ca6"
	ArtifactArchiveFormat     = gotoolbox.TarGzipArchive
	ArtifactInArchiveFilePath = "golangci-lint-" + Version + "-linux-riscv64/golangci-lint"
)
