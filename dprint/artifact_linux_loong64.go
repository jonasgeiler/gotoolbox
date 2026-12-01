//go:build linux && loong64

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-linux-loong64-musl"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.66.0/dprint-loongarch64-unknown-linux-musl.zip"
	ArtifactSHA256Digest       = "834b8911874f61b9f4f2e5265e5aa95280f86cf9a86b0fc58783ecf86a1b4041"
	ArtifactCacheName_glibc    = "dprint-v" + Version + "-linux-loong64-glibc"
	ArtifactDownloadURL_glibc  = "https://github.com/dprint/dprint/releases/download/0.66.0/dprint-loongarch64-unknown-linux-gnu.zip"
	ArtifactSHA256Digest_glibc = "dfcdc0f959092c030d201ea3ba10ad0e92cc4d9fbb3d0e84acf15edc39d910e4"
	ArtifactInArchiveFilePath  = "dprint"
)
