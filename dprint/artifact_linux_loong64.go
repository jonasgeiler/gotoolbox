//go:build linux && loong64

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-linux-loong64-musl"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.66.3/dprint-loongarch64-unknown-linux-musl.zip"
	ArtifactSHA256Digest       = "e8d2d9b79747270de4d1635b23651db9bf90ecb23b9cd3d29a635ae71d286f11"
	ArtifactCacheName_glibc    = "dprint-v" + Version + "-linux-loong64-glibc"
	ArtifactDownloadURL_glibc  = "https://github.com/dprint/dprint/releases/download/0.66.3/dprint-loongarch64-unknown-linux-gnu.zip"
	ArtifactSHA256Digest_glibc = "39384298c7a7178d1a71e190d9c85bf26300e07ff976171b85abeebac1bbc6d8"
	ArtifactInArchiveFilePath  = "dprint"
)
