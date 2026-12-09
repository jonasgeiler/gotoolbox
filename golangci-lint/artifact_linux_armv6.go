//go:build linux && arm.6

package main

import (
	"github.com/jonasgeiler/gotoolbox"
)

const (
	ArtifactCacheName         = "golangci-lint-v" + Version + "-linux-armv6"
	ArtifactDownloadURL       = "https://github.com/golangci/golangci-lint/releases/download/v2.16.0/golangci-lint-" + Version + "-linux-armv6.tar.gz"
	ArtifactSHA256Digest      = "e6f359928cae86af8fdc59aed493714f4fdfcd88c60e7c80b9dc50aeb025664f"
	ArtifactArchiveFormat     = gotoolbox.TarGzipArchive
	ArtifactInArchiveFilePath = "golangci-lint-" + Version + "-linux-armv6/golangci-lint"
)
