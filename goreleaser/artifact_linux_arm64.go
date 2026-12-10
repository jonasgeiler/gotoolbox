//go:build linux && arm64

package main

import (
	"github.com/jonasgeiler/gotoolbox"
)

const (
	ArtifactCacheName         = "goreleaser-v" + Version + "-linux-arm64"
	ArtifactDownloadURL       = "https://github.com/goreleaser/goreleaser/releases/download/v2.20.6/goreleaser_Linux_arm64.tar.gz"
	ArtifactSHA256Digest      = "c2186d626995175f51927d895e2a596dd2cf9da3be076349a39a20e7e0562b1b"
	ArtifactArchiveFormat     = gotoolbox.TarGzipArchive
	ArtifactInArchiveFilePath = "goreleaser"
)
