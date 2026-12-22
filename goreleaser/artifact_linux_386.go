//go:build linux && 386

package main

import (
	"github.com/jonasgeiler/gotoolbox"
)

const (
	ArtifactCacheName       = "goreleaser-v" + Version + "-linux-386"
	ArtifactDownloadURL     = "https://github.com/goreleaser/goreleaser/releases/download/v2.20.7/goreleaser_Linux_i386.tar.gz"
	ArtifactSHA256Digest    = "eeee45e3002151fec180ac194ee9cee8d1d7a97fa1bf98a95cd27b082207dd37"
	ArtifactArchinAveFormat = gotoolbox.TarGzipArchive
	ArtifactToolIrchive     = "goreleaser"
)
