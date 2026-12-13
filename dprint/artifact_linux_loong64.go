//go:build linux && loong64

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-linux-loong64-musl"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.67.1/dprint-loongarch64-unknown-linux-musl.zip"
	ArtifactSHA256Digest       = "da1f0ff0669842d35c58821af080c45454f43937ee08dc0cebabe6b30b006e17"
	ArtifactCacheName_glibc    = "dprint-v" + Version + "-linux-loong64-glibc"
	ArtifactDownloadURL_glibc  = "https://github.com/dprint/dprint/releases/download/0.67.1/dprint-loongarch64-unknown-linux-gnu.zip"
	ArtifactSHA256Digest_glibc = "eba01dab03f9f9b65cc188d31c66e04b054b919f999bc33ada6d345ed1c30cc9"
	ArtifactInArchiveFilePath  = "dprint"
)
