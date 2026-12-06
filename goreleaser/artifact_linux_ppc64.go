//go:build linux && ppc64

package main

import (
	"github.com/jonasgeiler/gotoolbox"
)

const (
	ArtifactCacheName         = "goreleaser-v" + Version + "-linux-ppc64"
	ArtifactDownloadURL       = "https://github.com/goreleaser/goreleaser/releases/download/v2.20.5/goreleaser_Linux_ppc64.tar.gz"
	ArtifactSHA256Digest      = "7becb493405aa2b9f6d986d4646e27f088c90d2c6124194bd5c81d65c5fe6818"
	ArtifactArchiveFormat     = gotoolbox.TarGzipArchive
	ArtifactInArchiveFilePath = "goreleaser"
)
