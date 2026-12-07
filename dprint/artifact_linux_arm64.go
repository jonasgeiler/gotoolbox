//go:build linux && arm64

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-linux-arm64-musl"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.66.2/dprint-aarch64-unknown-linux-musl.zip"
	ArtifactSHA256Digest       = "3c03ae80c6bc8a9da576af3b86435faa7aef952b165ef4b7c5808772470d3816"
	ArtifactCacheName_glibc    = "dprint-v" + Version + "-linux-arm64-glibc"
	ArtifactDownloadURL_glibc  = "https://github.com/dprint/dprint/releases/download/0.66.2/dprint-aarch64-unknown-linux-gnu.zip"
	ArtifactSHA256Digest_glibc = "72a5d3852aec6b0017f0cc67b10f397d104f312274dc26783bca501df77fb185"
	ArtifactInArchiveFilePath  = "dprint"
)
