//go:build linux && amd64

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-linux-amd64-musl"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.66.3/dprint-x86_64-unknown-linux-musl.zip"
	ArtifactSHA256Digest       = "ad0e7135fb82201352437aac13064396cd90e68421c43c2bde57b9d6bb5a9bd8"
	ArtifactCacheName_glibc    = "dprint-v" + Version + "-linux-amd64-glibc"
	ArtifactDownloadURL_glibc  = "https://github.com/dprint/dprint/releases/download/0.66.3/dprint-x86_64-unknown-linux-gnu.zip"
	ArtifactSHA256Digest_glibc = "37f4cbae7c51762ab373f0bf9629fa24238d163423640af8fbf9be9ef1c57ae0"
	ArtifactInArchiveFilePath  = "dprint"
)
