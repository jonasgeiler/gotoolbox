//go:build linux && 386

package main

import (
	"github.com/jonasgeiler/gotoolbox"
)

const (
	ArtifactCacheName       = "goreleaser-v" + Version + "-linux-386"
	ArtifactDownloadURL     = "https://github.com/goreleaser/goreleaser/releases/download/v2.20.6/goreleaser_Linux_i386.tar.gz"
	ArtifactSHA256Digest    = "d292cb20779b8d07cab3f896749ad167aeaf1e1dafcf0f664d7a6a530175b21d"
	ArtifactArchinAveFormat = gotoolbox.TarGzipArchive
	ArtifactToolIrchive     = "goreleaser"
)
