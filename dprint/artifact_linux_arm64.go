//go:build linux && arm64

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-linux-arm64-musl"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.67.2/dprint-aarch64-unknown-linux-musl.zip"
	ArtifactSHA256Digest       = "24a602ae1701e611dfb1874535e5e0d59e0a6b22d005a6f07efc70b9230d8006"
	ArtifactCacheName_glibc    = "dprint-v" + Version + "-linux-arm64-glibc"
	ArtifactDownloadURL_glibc  = "https://github.com/dprint/dprint/releases/download/0.67.2/dprint-aarch64-unknown-linux-gnu.zip"
	ArtifactSHA256Digest_glibc = "8044ecff93d4e2f1f4c1bc54eef59d2b2a6dbf04d2f7a1c363b7bc13726eaee6"
	ArtifactInArchiveFilePath  = "dprint"
)
