//go:build linux && ppc64le

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-linux-ppc64le-musl"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.66.0/dprint-powerpc64le-unknown-linux-musl.zip"
	ArtifactSHA256Digest       = "94f1aa895ea21b6e6d211b6086d390a46b4a16c681f01dada06b2347391e0154"
	ArtifactCacheName_glibc    = "dprint-v" + Version + "-linux-ppc64le-glibc"
	ArtifactDownloadURL_glibc  = "https://github.com/dprint/dprint/releases/download/0.66.0/dprint-powerpc64le-unknown-linux-gnu.zip"
	ArtifactSHA256Digest_glibc = "41972d6e179ac9101c73576d9a48bff4e0dc4e752697efcbd4c439b5b507e4ce"
	ArtifactInArchiveFilePath  = "dprint"
)
