package command

import (
	"github.com/dihedron/cache/command/run"
	"github.com/dihedron/cache/command/version"
)

// Commands is the set of root command groups.
type Commands struct {
	// Version prints dart version information and exits.
	Version version.Version `command:"version" alias:"v" description:"Show the command version and exit."`
	// Run runs the cache server.
	Run run.Run `command:"run" alias:"r" description:"Run the cache server."`
}
