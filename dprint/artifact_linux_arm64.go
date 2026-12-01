//go:build linux && arm64

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-linux-arm64-musl"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.66.0/dprint-aarch64-unknown-linux-musl.zip"
	ArtifactSHA256Digest       = "67262750eed60b3cc1d42ad2328ab4dcc89609b94ae99e69b45088687606bfae"
	ArtifactCacheName_glibc    = "dprint-v" + Version + "-linux-arm64-glibc"
	ArtifactDownloadURL_glibc  = "https://github.com/dprint/dprint/releases/download/0.66.0/dprint-aarch64-unknown-linux-gnu.zip"
	ArtifactSHA256Digest_glibc = "25944f675cb060ce32286c3aab3a8ba388d96ca37b2724dcb0f5ffb5abf0610b"
	ArtifactInArchiveFilePath  = "dprint"
)
