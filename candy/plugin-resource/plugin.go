// Package resourcekind is charly's `resource` plugin KIND: the `resource` word — exclusive
// host-resource tokens for GPU arbitration — served over the method table. Its `resolve` row
// answers the node's resolved value (the authored Resource canonicalised through spec.Resource)
// and the de-type request the GPU arbiter consumes (spec.ResourceResolveInput ->
// spec.ResourceResolveReply). Usable COMPILED-IN (NewServer via plugins_generated.go) OR served
// OUT-OF-PROCESS by the cmd/serve shim.
package resourcekind

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/storekit"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

//go:embed schema/*.cue
var schemaFS embed.FS

// NewMeta returns the shared describe half of this plugin's CharlyServer: its kind capability
// (Class "kind", word "resource", gate def `#ResourceInput`) and the CUE schema that defines
// it, imported from the contract.
func NewMeta() *sdk.Meta {
	return sdk.NewMeta(
		[]sdk.ProvidedCapability{{Class: "kind", Word: "resource", InputDef: "#ResourceInput"}},
		schemaFS)
}

// server serves the rows of the `kind` role this plugin provides. sdk.Meta answers `describe`
// (the capabilities this candy declares, the CUE source that validates the node's body) and
// embeds pb.UnimplementedCharlyServer, so every row this plugin does not serve refuses loudly
// instead of panicking.
type server struct{ *sdk.Meta }

// NewServer is the plugin's CharlyServer: the one constructor a per-plugin cmd/serve passes to
// transport.Main, and the one a shared charly-lib registry names for this plugin.
func NewServer() pb.CharlyServer { return server{NewMeta()} }

// Resolve answers the `resolve` row for the `resource` word. The host sends one node — its
// identity and its body — plus the call header, whose `key` is the registry key `<role>:<word>`
// that names the word this call is for. Two request bodies arrive on this row:
//
//   - an authored `resource:` entity: canonicalised through spec.Resource, so a key the schema
//     does not carry cannot survive;
//   - the resource de-type request (spec.ResourceResolveInput): projected into the
//     ResolvedResource the GPU arbiter consumes.
//
// The reply is `#ResolveOutput` `{value, digest}`: the value as it travels and the sha256 content
// address of exactly those bytes.
func (server) Resolve(_ context.Context, in *pb.ResolveInput) (*pb.ResolveOutput, error) {
	word, err := servedWord(in.GetHeaderJson())
	if err != nil {
		return nil, err
	}
	var node spec.NodeInput
	if len(in.GetResolve()) > 0 {
		if err := json.Unmarshal(in.GetResolve(), &node); err != nil {
			return nil, fmt.Errorf("%s kind: decode node: %w", word, err)
		}
	}
	body, err := json.Marshal(node.Body)
	if err != nil {
		return nil, fmt.Errorf("%s kind: marshal body: %w", word, err)
	}

	var value any
	var reqIn spec.ResourceResolveInput
	if err := json.Unmarshal(body, &reqIn); err == nil && len(reqIn.Resource) > 0 {
		reply, rerr := resolveResource(reqIn)
		if rerr != nil {
			return nil, rerr
		}
		value = reply
	} else {
		var entity spec.Resource
		if len(body) > 0 && string(body) != "null" {
			if err := json.Unmarshal(body, &entity); err != nil {
				return nil, fmt.Errorf("%s kind: decode entity: %w", word, err)
			}
		}
		value = entity
	}

	raw, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("%s kind: marshal resolved value: %w", word, err)
	}
	var carried spec.Opaque
	if err := json.Unmarshal(raw, &carried); err != nil {
		return nil, fmt.Errorf("%s kind: decode resolved value: %w", word, err)
	}
	valueBytes, err := json.Marshal(carried)
	if err != nil {
		return nil, fmt.Errorf("%s kind: marshal resolved value: %w", word, err)
	}
	digest, err := storekit.DigestOf(valueBytes)
	if err != nil {
		return nil, fmt.Errorf("%s kind: digest resolved value: %w", word, err)
	}
	out, err := json.Marshal(spec.ResolveOutput{Value: carried, Digest: spec.Digest(digest)})
	if err != nil {
		return nil, fmt.Errorf("%s kind: marshal reply: %w", word, err)
	}
	return &pb.ResolveOutput{Resolve: out}, nil
}

// servedWord reads the call header's registry key and returns its word. The header is JSON on the
// wire (`{call_id, key, deadline, grace}`); sdk keeps its own decoded copy unexported, so the
// plugin decodes the bytes it was sent.
func servedWord(headerJSON []byte) (string, error) {
	var h struct {
		Key string `json:"key"`
	}
	if len(headerJSON) > 0 {
		if err := json.Unmarshal(headerJSON, &h); err != nil {
			return "", fmt.Errorf("resource kind: decode call header: %w", err)
		}
	}
	role, word, ok := strings.Cut(h.Key, ":")
	if !ok || role != "kind" {
		return "", fmt.Errorf("resource kind: the call's key %q is not a kind key (<role>:<word>)", h.Key)
	}
	if word != "resource" {
		return "", fmt.Errorf("resource kind: the call names no word this plugin serves (header key %q)", h.Key)
	}
	return word, nil
}

// CLIMain is this plugin's command mode: a KIND serves rows over the method-table service and has
// no command of its own, so it refuses loudly rather than reporting success for work it never
// did.
func CLIMain(args []string) int {
	fmt.Fprintf(os.Stderr, "plugin-resource: no command mode (asked with %v); a kind serves the `resolve` row\n", args)
	return 2
}
