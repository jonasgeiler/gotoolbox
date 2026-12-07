//go:build linux && loong64

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-linux-loong64-musl"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.66.2/dprint-loongarch64-unknown-linux-musl.zip"
	ArtifactSHA256Digest       = "4e5131ac328ef8a79649c23b908d6671b0a20b276d9e128f6708b9da3a811be8"
	ArtifactCacheName_glibc    = "dprint-v" + Version + "-linux-loong64-glibc"
	ArtifactDownloadURL_glibc  = "https://github.com/dprint/dprint/releases/download/0.66.2/dprint-loongarch64-unknown-linux-gnu.zip"
	ArtifactSHA256Digest_glibc = "d94762cd5b4fc00ffb8e3499dbb590974ff7ab3094f3ec48b92ebeb86364631a"
	ArtifactInArchiveFilePath  = "dprint"
)
