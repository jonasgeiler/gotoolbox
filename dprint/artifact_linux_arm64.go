//go:build linux && arm64

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-linux-arm64-musl"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.66.1/dprint-aarch64-unknown-linux-musl.zip"
	ArtifactSHA256Digest       = "2f1178a8448b605736a105fabd7025421f6ddebe7096643502bf3fddaa7e2c8e"
	ArtifactCacheName_glibc    = "dprint-v" + Version + "-linux-arm64-glibc"
	ArtifactDownloadURL_glibc  = "https://github.com/dprint/dprint/releases/download/0.66.1/dprint-aarch64-unknown-linux-gnu.zip"
	ArtifactSHA256Digest_glibc = "eebbf3192819e8b35c1930ac0ce38f807960e25506984334a154fd5a3dfdcd99"
	ArtifactInArchiveFilePath  = "dprint"
)
