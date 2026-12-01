//go:build linux && amd64

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-linux-amd64-musl"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.66.1/dprint-x86_64-unknown-linux-musl.zip"
	ArtifactSHA256Digest       = "ef4015037160f1137120eb2e10f89350803bbf55dd055e3922a64762efb10d39"
	ArtifactCacheName_glibc    = "dprint-v" + Version + "-linux-amd64-glibc"
	ArtifactDownloadURL_glibc  = "https://github.com/dprint/dprint/releases/download/0.66.1/dprint-x86_64-unknown-linux-gnu.zip"
	ArtifactSHA256Digest_glibc = "6cdca80d5a49a2782c08200a74bdb95579140365fef24dd7c48242d31c3d2991"
	ArtifactInArchiveFilePath  = "dprint"
)
