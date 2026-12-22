//go:build windows && 386

package main

import (
	"github.com/jonasgeiler/gotoolbox"
)

const (
	ArtifactCacheName         = "goreleaser-v" + Version + "-windows-386"
	ArtifactDownloadURL       = "https://github.com/goreleaser/goreleaser/releases/download/v2.20.7/goreleaser_Windows_i386.zip"
	ArtifactSHA256Digest      = "90ee7ef81c44a67cc62abc181a89a0eb6353df28c4f9177d5b90df241fc94f6b"
	ArtifactArchiveFormat     = gotoolbox.ZipArchive
	ArtifactInArchiveFilePath = "goreleaser.exe"
)
