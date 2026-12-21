//go:build darwin && arm64

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-darwin-arm64"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.67.2/dprint-aarch64-apple-darwin.zip"
	ArtifactSHA256Digest       = "81af5adc3d9e5a18a039946b5f2e8ae2f3f429e91b908a7c42b9ef7a962d653e"
	ArtifactCacheName_glibc    = ""
	ArtifactDownloadURL_glibc  = ""
	ArtifactSHA256Digest_glibc = ""
	ArtifactInArchiveFilePath  = "dprint"
)
