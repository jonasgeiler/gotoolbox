//go:build linux && amd64

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-linux-amd64-musl"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.67.1/dprint-x86_64-unknown-linux-musl.zip"
	ArtifactSHA256Digest       = "a93bcc0748dbcbed274d123bbbee415247e06a118157963e54e069588ca8bbb0"
	ArtifactCacheName_glibc    = "dprint-v" + Version + "-linux-amd64-glibc"
	ArtifactDownloadURL_glibc  = "https://github.com/dprint/dprint/releases/download/0.67.1/dprint-x86_64-unknown-linux-gnu.zip"
	ArtifactSHA256Digest_glibc = "86871d5d944a9bd8d8827226ccf9620aa02c8e8165f98c1e6199a301ebb6e44b"
	ArtifactInArchiveFilePath  = "dprint"
)
