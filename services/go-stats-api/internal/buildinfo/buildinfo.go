// Package buildinfo identifica a versão do binário nos logs.
package buildinfo

import "runtime/debug"

// Version é definida no build:
//
//	go build -ldflags "-X github.com/pgalocha/lobbysheriff/services/go-stats-api/internal/buildinfo.Version=<commit>"
//
// (o Dockerfile e o workflow do export fazem-no). Vazia = usa a informação
// do Git que o Go embebe no binário, se existir.
var Version string

// String devolve a versão: Version, o commit do Git (com "-dirty" se havia
// alterações por fazer commit) ou "dev".
func String() string {
	if Version != "" {
		return Version
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "dev"
	}
	return fromSettings(info.Settings)
}

func fromSettings(settings []debug.BuildSetting) string {
	var rev string
	var dirty bool
	for _, s := range settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			dirty = s.Value == "true"
		}
	}
	if rev == "" {
		return "dev"
	}
	if len(rev) > 12 {
		rev = rev[:12]
	}
	if dirty {
		rev += "-dirty"
	}
	return rev
}
