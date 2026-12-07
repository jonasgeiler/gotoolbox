//go:build linux && amd64

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-linux-amd64-musl"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.66.2/dprint-x86_64-unknown-linux-musl.zip"
	ArtifactSHA256Digest       = "31df5d6a369c478582ca83b4a64fb3eb9bb592a5c2fd8416969c3c5eb55137e3"
	ArtifactCacheName_glibc    = "dprint-v" + Version + "-linux-amd64-glibc"
	ArtifactDownloadURL_glibc  = "https://github.com/dprint/dprint/releases/download/0.66.2/dprint-x86_64-unknown-linux-gnu.zip"
	ArtifactSHA256Digest_glibc = "3d2156e7b1efb45405257d55913d5ab640179673b9b10a4cd08dfea0c9f576d1"
	ArtifactInArchiveFilePath  = "dprint"
)
