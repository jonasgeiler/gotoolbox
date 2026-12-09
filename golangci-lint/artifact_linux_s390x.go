//go:build linux && s390x

package main

import (
	"github.com/jonasgeiler/gotoolbox"
)

const (
	ArtifactCacheName         = "golangci-lint-v" + Version + "-linux-s390x"
	ArtifactDownloadURL       = "https://github.com/golangci/golangci-lint/releases/download/v2.16.0/golangci-lint-" + Version + "-linux-s390x.tar.gz"
	ArtifactSHA256Digest      = "ee7226b566c2a519a70748e3fe6071d2c09a0990049c1738863d7394606a4495"
	ArtifactArchiveFormat     = gotoolbox.TarGzipArchive
	ArtifactInArchiveFilePath = "golangci-lint-" + Version + "-linux-s390x/golangci-lint"
)
