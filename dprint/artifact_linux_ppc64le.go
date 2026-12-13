//go:build linux && ppc64le

package main

//goland:noinspection GoSnakeCaseUsage
const (
	ArtifactCacheName          = "dprint-v" + Version + "-linux-ppc64le-musl"
	ArtifactDownloadURL        = "https://github.com/dprint/dprint/releases/download/0.67.1/dprint-powerpc64le-unknown-linux-musl.zip"
	ArtifactSHA256Digest       = "f6693eaf5669a494dc7af069d7cab6b8552353e1cf4f3b12172084681fba4024"
	ArtifactCacheName_glibc    = "dprint-v" + Version + "-linux-ppc64le-glibc"
	ArtifactDownloadURL_glibc  = "https://github.com/dprint/dprint/releases/download/0.67.1/dprint-powerpc64le-unknown-linux-gnu.zip"
	ArtifactSHA256Digest_glibc = "15792279f57a47a37ff154dec192f4dc88af0b5a3ba126ed4cb18ba493752af0"
	ArtifactInArchiveFilePath  = "dprint"
)
