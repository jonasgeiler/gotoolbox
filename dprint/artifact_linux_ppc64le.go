//go:build linux && ppc64le

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-linux-ppc64le-musl"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.66.3/dprint-powerpc64le-unknown-linux-musl.zip"
	ArtifactSHA256Digest       = "79db48d199f2e5f0bbb3abc6cc53554196ad25b0cf1b070a276849b6a607c923"
	ArtifactCacheName_glibc    = "dprint-v" + Version + "-linux-ppc64le-glibc"
	ArtifactDownloadURL_glibc  = "https://github.com/dprint/dprint/releases/download/0.66.3/dprint-powerpc64le-unknown-linux-gnu.zip"
	ArtifactSHA256Digest_glibc = "c63b1761d6ebc017155c168c6cfca869a9666bbfd0f89d3eb11ba2f74de5351a"
	ArtifactInArchiveFilePath  = "dprint"
)
