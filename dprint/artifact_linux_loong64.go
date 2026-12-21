//go:build linux && loong64

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-linux-loong64-musl"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.67.2/dprint-loongarch64-unknown-linux-musl.zip"
	ArtifactSHA256Digest       = "e1d921876e6a335a449c7c26746660339dcacf04cce2f130a0f9cad2f4e9faab"
	ArtifactCacheName_glibc    = "dprint-v" + Version + "-linux-loong64-glibc"
	ArtifactDownloadURL_glibc  = "https://github.com/dprint/dprint/releases/download/0.67.2/dprint-loongarch64-unknown-linux-gnu.zip"
	ArtifactSHA256Digest_glibc = "266f7879ef45c525b58c564c2a73f6edfdfecdf8cffddb34ca18178fc34a6180"
	ArtifactInArchiveFilePath  = "dprint"
)
