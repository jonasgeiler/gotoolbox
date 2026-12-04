//go:build linux && 386

package main

import (
	"github.com/jonasgeiler/gotoolbox"
)

const (
	ArtifactCacheName       = "goreleaser-v" + Version + "-linux-386"
	ArtifactDownloadURL     = "https://github.com/goreleaser/goreleaser/releases/download/v2.20.4/goreleaser_Linux_i386.tar.gz"
	ArtifactSHA256Digest    = "c386c1eb63d14334e3f5e33580c92a02d6d7e43f64983ebdd6ae1cc53e1c46c2"
	ArtifactArchinAveFormat = gotoolbox.TarGzipArchive
	ArtifactToolIrchive     = "goreleaser"
)
