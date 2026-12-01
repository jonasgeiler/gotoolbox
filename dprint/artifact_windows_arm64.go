//go:build windows && arm64

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-windows-arm64-msvc"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.66.1/dprint-aarch64-pc-windows-msvc.zip"
	ArtifactSHA256Digest       = "c79cd2d8a9e4585af27d02bc3e8c5ef12346ba6b0af7ddc1cf9750fedf31d9fb"
	ArtifactCacheName_glibc    = ""
	ArtifactDownloadURL_glibc  = ""
	ArtifactSHA256Digest_glibc = ""
	ArtifactInArchiveFilePath  = "dprint.exe"
)
