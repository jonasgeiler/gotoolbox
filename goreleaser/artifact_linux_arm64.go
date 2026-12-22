//go:build linux && arm64

package main

import (
	"github.com/jonasgeiler/gotoolbox"
)

const (
	ArtifactCacheName         = "goreleaser-v" + Version + "-linux-arm64"
	ArtifactDownloadURL       = "https://github.com/goreleaser/goreleaser/releases/download/v2.20.7/goreleaser_Linux_arm64.tar.gz"
	ArtifactSHA256Digest      = "afd3adc9721a82a754d79bb0f5e9c985dd763e76b08fa055fcca4e3630585672"
	ArtifactArchiveFormat     = gotoolbox.TarGzipArchive
	ArtifactInArchiveFilePath = "goreleaser"
)
