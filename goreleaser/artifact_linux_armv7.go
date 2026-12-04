//go:build linux && arm.7

package main

import (
	"github.com/jonasgeiler/gotoolbox"
)

const (
	ArtifactCacheName         = "goreleaser-v" + Version + "-linux-armv7"
	ArtifactDownloadURL       = "https://github.com/goreleaser/goreleaser/releases/download/v2.20.4/goreleaser_Linux_armv7.tar.gz"
	ArtifactSHA256Digest      = "35d4552d81267a3556cafe58992eee34b4debdf0c9ee66d1ced788dbf0d6bcea"
	ArtifactArchiveFormat     = gotoolbox.TarGzipArchive
	ArtifactInArchiveFilePath = "goreleaser"
)
