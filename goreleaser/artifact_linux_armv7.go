//go:build linux && arm.7

package main

import (
	"github.com/jonasgeiler/gotoolbox"
)

const (
	ArtifactCacheName         = "goreleaser-v" + Version + "-linux-armv7"
	ArtifactDownloadURL       = "https://github.com/goreleaser/goreleaser/releases/download/v2.20.6/goreleaser_Linux_armv7.tar.gz"
	ArtifactSHA256Digest      = "7528b65bb1fa26a0fb1481bc4d379a694fd350bd6e9dddd65a31a8bbea685479"
	ArtifactArchiveFormat     = gotoolbox.TarGzipArchive
	ArtifactInArchiveFilePath = "goreleaser"
)
