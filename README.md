# plugin-resource

The `resource` plugin kind for OpenCharly — the authored `resource:` entity
(exclusive host-resource tokens for GPU arbitration).

`plugin-resource` is a **kind provider** serving the `resolve` row of the method
table: an authored `resource:` entity canonicalised through `spec.Resource`, and
the de-type request projected into the `ResolvedResource` the GPU arbiter
consumes. Its gate def imports the contract's `#Resource`. It serves itself in
**both** placements (compiled-in or out-of-process).

## What it provides

| Capability | Surface |
|---|---|
| `kind:resource` | `resolve` for the authored `resource:` entity (the `resource:` kind) |

## How to use it

Compose the plugin candy where a box or deploy authors a `resource:` node:

```yaml
- '@github.com/opencharly/plugin-resource/candy/plugin-resource:<tag>'
```

## Layout

- `candy/plugin-resource/` — the plugin module: `plugin.go` (the kind server +
  `NewMeta()`), `resolve.go` (the de-type projection), `schema/resource.cue`
  (imports the contract's `#Resource`), `params/cue_types_gen.go`,
  `cmd/serve/main.go`.
- `charly.yml` — the root project manifest (`discover: candy`).
- `.github/workflows/tag-on-merge.yml` — the CalVer tag at every merge commit.

## Related

- Owning skill: `/charly-internals:plugin` — the plugin/provider model and the
  kind-decode seam this provider implements. This candy carries no `skill:`
  entity of its own; the gap is tracked in
  [opencharly/opencharly#291](https://github.com/opencharly/opencharly/issues/291).
- `/charly-image:layer` — the candy authoring surface.
- [`opencharly/charly`](https://github.com/opencharly/charly) — the charly CLI.
