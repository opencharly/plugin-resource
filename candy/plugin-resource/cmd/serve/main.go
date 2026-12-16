// Command serve is the OUT-OF-PROCESS entrypoint for the resource kind plugin: a thin shim
// serving the importable CharlyServer over go-plugin gRPC (the SAME server compiles INTO charly
// in-process via plugins_generated.go).
package main

import (
	resourcekind "github.com/opencharly/plugin-resource/candy/plugin-resource"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Main(resourcekind.NewServer(), resourcekind.CLIMain) }
