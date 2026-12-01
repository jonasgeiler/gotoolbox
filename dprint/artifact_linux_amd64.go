//go:build linux && amd64

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-linux-amd64-musl"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.66.0/dprint-x86_64-unknown-linux-musl.zip"
	ArtifactSHA256Digest       = "861b8d774f48274fa2adc4d6e36dcfa1754b0c908694c27cecc0e1b4826d536c"
	ArtifactCacheName_glibc    = "dprint-v" + Version + "-linux-amd64-glibc"
	ArtifactDownloadURL_glibc  = "https://github.com/dprint/dprint/releases/download/0.66.0/dprint-x86_64-unknown-linux-gnu.zip"
	ArtifactSHA256Digest_glibc = "38096e06f17f197a9ac7d17cee7cd1c9cfb09d40803eda7b586f975724b770f4"
	ArtifactInArchiveFilePath  = "dprint"
)
