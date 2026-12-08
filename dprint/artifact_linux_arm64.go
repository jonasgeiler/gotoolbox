//go:build linux && arm64

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-linux-arm64-musl"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.66.3/dprint-aarch64-unknown-linux-musl.zip"
	ArtifactSHA256Digest       = "f6e0c7072a760911851232dc7e1d7b33eed4dd507a4f90892f21eaea05cbeb98"
	ArtifactCacheName_glibc    = "dprint-v" + Version + "-linux-arm64-glibc"
	ArtifactDownloadURL_glibc  = "https://github.com/dprint/dprint/releases/download/0.66.3/dprint-aarch64-unknown-linux-gnu.zip"
	ArtifactSHA256Digest_glibc = "434c0da674ecd9202e7cafc3058c19d31d60703eece6a25def5f57e6c6a0a4e8"
	ArtifactInArchiveFilePath  = "dprint"
)
