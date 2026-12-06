//go:build darwin && arm64

package main

import (
	"github.com/jonasgeiler/gotoolbox"
)

const (
	ArtifactCacheName         = "goreleaser-v" + Version + "-darwin-arm64"
	ArtifactDownloadURL       = "https://github.com/goreleaser/goreleaser/releases/download/v2.20.5/goreleaser_Darwin_arm64.tar.gz"
	ArtifactSHA256Digest      = "9e7f980b6d09e98d257570f2404232c4dfbec734d3812eabff6bf0d99277a3cf"
	ArtifactArchiveFormat     = gotoolbox.TarGzipArchive
	ArtifactInArchiveFilePath = "goreleaser"
)
