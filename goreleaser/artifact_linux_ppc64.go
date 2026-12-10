//go:build linux && ppc64

package main

import (
	"github.com/jonasgeiler/gotoolbox"
)

const (
	ArtifactCacheName         = "goreleaser-v" + Version + "-linux-ppc64"
	ArtifactDownloadURL       = "https://github.com/goreleaser/goreleaser/releases/download/v2.20.6/goreleaser_Linux_ppc64.tar.gz"
	ArtifactSHA256Digest      = "09b97273d4688054d294fe5b2d6ca6ec138c392542db029ca23aed0452ca6157"
	ArtifactArchiveFormat     = gotoolbox.TarGzipArchive
	ArtifactInArchiveFilePath = "goreleaser"
)
