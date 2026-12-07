//go:build darwin && amd64

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-darwin-amd64"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.66.2/dprint-x86_64-apple-darwin.zip"
	ArtifactSHA256Digest       = "e5da382d1aaa0485ef98aa8c12abe01fb83427b6db38d6a49e09d0fe9c7292a9"
	ArtifactCacheName_glibc    = ""
	ArtifactDownloadURL_glibc  = ""
	ArtifactSHA256Digest_glibc = ""
	ArtifactInArchiveFilePath  = "dprint"
)
