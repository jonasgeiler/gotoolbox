//go:build linux && amd64

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-linux-amd64-musl"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.67.2/dprint-x86_64-unknown-linux-musl.zip"
	ArtifactSHA256Digest       = "55a55786eda77ab603625169322bdc7d37c8de692adc70886724ee64fb78e269"
	ArtifactCacheName_glibc    = "dprint-v" + Version + "-linux-amd64-glibc"
	ArtifactDownloadURL_glibc  = "https://github.com/dprint/dprint/releases/download/0.67.2/dprint-x86_64-unknown-linux-gnu.zip"
	ArtifactSHA256Digest_glibc = "ad35291c4ebbb00541464f74ad47691e265e8d096f17d6a47ad32f853a75ab2b"
	ArtifactInArchiveFilePath  = "dprint"
)
