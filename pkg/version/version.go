package version

// Version and BuildTime are set at build time via -ldflags.
//
//	go build -ldflags "-X github.com/888zxc/microfast/pkg/version.Version=v1.0.0"
var (
	Version   = "dev"
	BuildTime = "unknown"
)
