//go:build linux && 386

package main

import (
	"github.com/jonasgeiler/gotoolbox"
)

const (
	ArtifactCacheName       = "goreleaser-v" + Version + "-linux-386"
	ArtifactDownloadURL     = "https://github.com/goreleaser/goreleaser/releases/download/v2.20.5/goreleaser_Linux_i386.tar.gz"
	ArtifactSHA256Digest    = "72c5b3a77d703ed60d4ae3f57172c5e95a5d475d9ecdcd6e4271fb5400fd81b2"
	ArtifactArchinAveFormat = gotoolbox.TarGzipArchive
	ArtifactToolIrchive     = "goreleaser"
)
