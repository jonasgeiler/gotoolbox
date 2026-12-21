//go:build linux && ppc64le

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-linux-ppc64le-musl"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.67.2/dprint-powerpc64le-unknown-linux-musl.zip"
	ArtifactSHA256Digest       = "fb697e1da4da079881705b5d44fc9d49ffc3bc4b1ba11756a169c4223a84cf2f"
	ArtifactCacheName_glibc    = "dprint-v" + Version + "-linux-ppc64le-glibc"
	ArtifactDownloadURL_glibc  = "https://github.com/dprint/dprint/releases/download/0.67.2/dprint-powerpc64le-unknown-linux-gnu.zip"
	ArtifactSHA256Digest_glibc = "eab76ea2821ed19bcffe629d8c8bf604166394c3363b292a23919e9ec076ab64"
	ArtifactInArchiveFilePath  = "dprint"
)
