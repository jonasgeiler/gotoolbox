//go:build darwin && arm64

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-darwin-arm64"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.66.0/dprint-aarch64-apple-darwin.zip"
	ArtifactSHA256Digest       = "458ea1e73b12c040ce3faee82bf5ddc8bfd8e0db66754a5dc355b7e50b9aa79e"
	ArtifactCacheName_glibc    = ""
	ArtifactDownloadURL_glibc  = ""
	ArtifactSHA256Digest_glibc = ""
	ArtifactInArchiveFilePath  = "dprint"
)
