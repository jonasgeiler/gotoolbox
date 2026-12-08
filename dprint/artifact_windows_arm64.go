//go:build windows && arm64

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-windows-arm64-msvc"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.66.3/dprint-aarch64-pc-windows-msvc.zip"
	ArtifactSHA256Digest       = "cc2643f24af6f6d0f99b591be181bec5efdbc0b323c7c1bdc8dc9726b0b2b606"
	ArtifactCacheName_glibc    = ""
	ArtifactDownloadURL_glibc  = ""
	ArtifactSHA256Digest_glibc = ""
	ArtifactInArchiveFilePath  = "dprint.exe"
)
