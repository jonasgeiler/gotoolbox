//go:build linux && arm.7

package main

import (
	"github.com/jonasgeiler/gotoolbox"
)

const (
	ArtifactCacheName         = "goreleaser-v" + Version + "-linux-armv7"
	ArtifactDownloadURL       = "https://github.com/goreleaser/goreleaser/releases/download/v2.20.5/goreleaser_Linux_armv7.tar.gz"
	ArtifactSHA256Digest      = "ef653cf45fda9bbe4f16f37cfc28efba49fcd76b90dbf9dd3392f0d14894110c"
	ArtifactArchiveFormat     = gotoolbox.TarGzipArchive
	ArtifactInArchiveFilePath = "goreleaser"
)
