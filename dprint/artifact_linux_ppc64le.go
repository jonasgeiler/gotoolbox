//go:build linux && ppc64le

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-linux-ppc64le-musl"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.66.2/dprint-powerpc64le-unknown-linux-musl.zip"
	ArtifactSHA256Digest       = "c5a90a00902cc41a1ec4c7c9e0ddede378b14a6cd45c8b1d8e8ef7d21e62ca84"
	ArtifactCacheName_glibc    = "dprint-v" + Version + "-linux-ppc64le-glibc"
	ArtifactDownloadURL_glibc  = "https://github.com/dprint/dprint/releases/download/0.66.2/dprint-powerpc64le-unknown-linux-gnu.zip"
	ArtifactSHA256Digest_glibc = "351904b7a73f65bd8cef7bbdc6608c0e08ada639505d4be4b699879a11151e67"
	ArtifactInArchiveFilePath  = "dprint"
)
