//go:build windows && 386

package main

import (
	"github.com/jonasgeiler/gotoolbox"
)

const (
	ArtifactCacheName         = "goreleaser-v" + Version + "-windows-386"
	ArtifactDownloadURL       = "https://github.com/goreleaser/goreleaser/releases/download/v2.20.6/goreleaser_Windows_i386.zip"
	ArtifactSHA256Digest      = "de1c3d68c11a5b74c6f4c0dc61d7a6bbb783ae8e04f73efa22f74af5fe1f8549"
	ArtifactArchiveFormat     = gotoolbox.ZipArchive
	ArtifactInArchiveFilePath = "goreleaser.exe"
)
