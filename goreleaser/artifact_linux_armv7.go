//go:build linux && arm.7

package main

import (
	"github.com/jonasgeiler/gotoolbox"
)

const (
	ArtifactCacheName         = "goreleaser-v" + Version + "-linux-armv7"
	ArtifactDownloadURL       = "https://github.com/goreleaser/goreleaser/releases/download/v2.20.7/goreleaser_Linux_armv7.tar.gz"
	ArtifactSHA256Digest      = "0d6a9b7448da6828d5c6027eb9925991f62ce98756c05241d8f623cc80cfa8f6"
	ArtifactArchiveFormat     = gotoolbox.TarGzipArchive
	ArtifactInArchiveFilePath = "goreleaser"
)
