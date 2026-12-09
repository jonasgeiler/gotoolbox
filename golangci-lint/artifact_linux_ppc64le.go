//go:build linux && ppc64le

package main

import (
	"github.com/jonasgeiler/gotoolbox"
)

const (
	ArtifactCacheName         = "golangci-lint-v" + Version + "-linux-ppc64le"
	ArtifactDownloadURL       = "https://github.com/golangci/golangci-lint/releases/download/v2.16.0/golangci-lint-" + Version + "-linux-ppc64le.tar.gz"
	ArtifactSHA256Digest      = "a0de0501a5b98f77f36df135649100ca2a407cebfae1e905e776f9f3dc437d93"
	ArtifactArchiveFormat     = gotoolbox.TarGzipArchive
	ArtifactInArchiveFilePath = "golangci-lint-" + Version + "-linux-ppc64le/golangci-lint"
)
