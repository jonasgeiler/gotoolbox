//go:build linux && arm64

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-linux-arm64-musl"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.67.1/dprint-aarch64-unknown-linux-musl.zip"
	ArtifactSHA256Digest       = "5a6e9839d32578c2e723d847408343ca887c6c9795c7421b39384f9fe239112c"
	ArtifactCacheName_glibc    = "dprint-v" + Version + "-linux-arm64-glibc"
	ArtifactDownloadURL_glibc  = "https://github.com/dprint/dprint/releases/download/0.67.1/dprint-aarch64-unknown-linux-gnu.zip"
	ArtifactSHA256Digest_glibc = "dc0552cdc704d35a2e107ea6fcc4be29204f591186ac23db0b9c24c7c6e8addd"
	ArtifactInArchiveFilePath  = "dprint"
)
