//go:build linux && loong64

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-linux-loong64-musl"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.66.1/dprint-loongarch64-unknown-linux-musl.zip"
	ArtifactSHA256Digest       = "26ae07290b6341d3583eb740b4e056247200a3edfa743216adbe9f3e2858e345"
	ArtifactCacheName_glibc    = "dprint-v" + Version + "-linux-loong64-glibc"
	ArtifactDownloadURL_glibc  = "https://github.com/dprint/dprint/releases/download/0.66.1/dprint-loongarch64-unknown-linux-gnu.zip"
	ArtifactSHA256Digest_glibc = "66f002cebfb500fb70e86bf84d1bd8bbb271b76a5d72b4d57f1e46d6c3b22b92"
	ArtifactInArchiveFilePath  = "dprint"
)
