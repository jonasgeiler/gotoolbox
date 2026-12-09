//go:build linux && arm64

package main

import (
	"github.com/jonasgeiler/gotoolbox"
)

const (
	ArtifactCacheName         = "golangci-lint-v" + Version + "-linux-arm64"
	ArtifactDownloadURL       = "https://github.com/golangci/golangci-lint/releases/download/v2.16.0/golangci-lint-" + Version + "-linux-arm64.tar.gz"
	ArtifactSHA256Digest      = "528fd13315d32c624407cbd1f8e0193cbb469c3911ff5c998fbc5a40091e1066"
	ArtifactArchiveFormat     = gotoolbox.TarGzipArchive
	ArtifactInArchiveFilePath = "golangci-lint-" + Version + "-linux-arm64/golangci-lint"
)
