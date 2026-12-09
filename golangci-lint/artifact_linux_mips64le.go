//go:build linux && mips64le

package main

import (
	"github.com/jonasgeiler/gotoolbox"
)

const (
	ArtifactCacheName         = "golangci-lint-v" + Version + "-linux-mips64le"
	ArtifactDownloadURL       = "https://github.com/golangci/golangci-lint/releases/download/v2.16.0/golangci-lint-" + Version + "-linux-mips64le.tar.gz"
	ArtifactSHA256Digest      = "26591c0fc944c5e305509cd0b6f7dd3658ec5147e0f96c49f4411554593842f1"
	ArtifactArchiveFormat     = gotoolbox.TarGzipArchive
	ArtifactInArchiveFilePath = "golangci-lint-" + Version + "-linux-mips64le/golangci-lint"
)
