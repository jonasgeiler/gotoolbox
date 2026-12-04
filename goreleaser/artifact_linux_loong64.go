//go:build linux && loong64

package main

import (
	"github.com/jonasgeiler/gotoolbox"
)

const (
	ArtifactCacheName         = "goreleaser-v" + Version + "-linux-loong64"
	ArtifactDownloadURL       = "https://github.com/goreleaser/goreleaser/releases/download/v2.20.4/goreleaser_Linux_loong64.tar.gz"
	ArtifactSHA256Digest      = "6203bdf31a199fb58085eef7e310caf0375553b47cb675d400c4377e7f0dbabe"
	ArtifactArchiveFormat     = gotoolbox.TarGzipArchive
	ArtifactInArchiveFilePath = "goreleaser"
)
