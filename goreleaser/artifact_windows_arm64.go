//go:build windows && arm64

package main

import (
	"github.com/jonasgeiler/gotoolbox"
)

const (
	ArtifactCacheName         = "goreleaser-v" + Version + "-windows-arm64"
	ArtifactDownloadURL       = "https://github.com/goreleaser/goreleaser/releases/download/v2.20.4/goreleaser_Windows_arm64.zip"
	ArtifactSHA256Digest      = "f7a9c059975f988cc7f7d5de1c6f1c2adb597a2d5939276d40d8c9615acfac16"
	ArtifactArchiveFormat     = gotoolbox.ZipArchive
	ArtifactInArchiveFilePath = "goreleaser.exe"
)
