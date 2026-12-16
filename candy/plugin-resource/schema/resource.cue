package schema

// resource.cue — the `resource:` kind's authored body IS the contract's #Resource.
//
// The definition has one home (D-SCH-2, D-PAT-2): this package imports the `spec` module and
// restates nothing, so a field the contract adds, renames or retires reaches this gate the
// moment the plugin's module pin moves — there is no copy to keep in step, and no parity test
// is needed to keep one honest.

import "github.com/opencharly/spec/schema"

// #ResourceInput — the `resource:` node's body, under the contract's own definition.
#ResourceInput: schema.#Resource
