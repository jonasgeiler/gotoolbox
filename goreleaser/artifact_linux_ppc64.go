//go:build linux && ppc64

package main

import (
	"github.com/jonasgeiler/gotoolbox"
)

const (
	ArtifactCacheName         = "goreleaser-v" + Version + "-linux-ppc64"
	ArtifactDownloadURL       = "https://github.com/goreleaser/goreleaser/releases/download/v2.20.4/goreleaser_Linux_ppc64.tar.gz"
	ArtifactSHA256Digest      = "acdc469499eb23f34a713e5f4b4304e370ccc3ebfa014182653079f52f3e4019"
	ArtifactArchiveFormat     = gotoolbox.TarGzipArchive
	ArtifactInArchiveFilePath = "goreleaser"
)
