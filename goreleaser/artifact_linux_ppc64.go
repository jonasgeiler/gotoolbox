//go:build linux && ppc64

package main

import (
	"github.com/jonasgeiler/gotoolbox"
)

const (
	ArtifactCacheName         = "goreleaser-v" + Version + "-linux-ppc64"
	ArtifactDownloadURL       = "https://github.com/goreleaser/goreleaser/releases/download/v2.20.7/goreleaser_Linux_ppc64.tar.gz"
	ArtifactSHA256Digest      = "8ef7b5c5443b137dcc8d555b0ce396ea25a5e09268322a45eb96476f9eb46e1f"
	ArtifactArchiveFormat     = gotoolbox.TarGzipArchive
	ArtifactInArchiveFilePath = "goreleaser"
)
