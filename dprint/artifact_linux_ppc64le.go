//go:build linux && ppc64le

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-linux-ppc64le-musl"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.66.1/dprint-powerpc64le-unknown-linux-musl.zip"
	ArtifactSHA256Digest       = "eb91de4755e4e27d3b757ffe7c4c8f68a2107969430aa4e32a1ddc8dbca0ec2c"
	ArtifactCacheName_glibc    = "dprint-v" + Version + "-linux-ppc64le-glibc"
	ArtifactDownloadURL_glibc  = "https://github.com/dprint/dprint/releases/download/0.66.1/dprint-powerpc64le-unknown-linux-gnu.zip"
	ArtifactSHA256Digest_glibc = "c4be8f005ab28831f2011ecb2776878f853114b1231ae41c64a226168e3fa56d"
	ArtifactInArchiveFilePath  = "dprint"
)
