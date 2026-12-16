package resourcekind

// schema_compose_test.go — the control the imported schema needs: it composes through the
// module-aware compose the host and the params generator use, and #ResourceInput enforces the
// contract's shape (both a bare token and a GPU selector are valid; an empty vendor is not).

import (
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"

	"github.com/opencharly/spec/schemacompose"
)

func TestServedSchemaImportsTheContract(t *testing.T) {
	ctx := cuecontext.New()
	schema, err := schemacompose.ServedSchema(ctx, schemaFS, "schema")
	if err != nil {
		t.Fatalf("compose the served schema: %v", err)
	}
	def := schema.LookupPath(cue.ParsePath("#ResourceInput"))
	if err := def.Err(); err != nil {
		t.Fatalf("#ResourceInput is not defined in the composed schema: %v", err)
	}
	for _, good := range []string{`{}`, `{gpu: {vendor: "10DE"}}`} {
		if err := def.Unify(ctx.CompileString(good)).Validate(cue.Concrete(true)); err != nil {
			t.Errorf("#ResourceInput refused a body the contract admits (%s): %v", good, err)
		}
	}
	bad := ctx.CompileString(`{gpu: {vendor: ""}}`)
	if err := def.Unify(bad).Validate(cue.Concrete(true)); err == nil {
		t.Error(`#ResourceInput accepted an empty gpu vendor — the contract's #GpuSelector requires vendor: string & !=""`)
	}
}
