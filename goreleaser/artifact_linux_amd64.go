//go:build linux && amd64

package main

import (
	"github.com/jonasgeiler/gotoolbox"
)

const (
	ArtifactCacheName         = "goreleaser-v" + Version + "-linux-amd64"
	ArtifactDownloadURL       = "https://github.com/goreleaser/goreleaser/releases/download/v2.20.6/goreleaser_Linux_x86_64.tar.gz"
	ArtifactSHA256Digest      = "73322553fcadde34cb79b8f889d97f08065d9eb33d54aa99a14500fd3c3def02"
	ArtifactArchiveFormat     = gotoolbox.TarGzipArchive
	ArtifactInArchiveFilePath = "goreleaser"
)
