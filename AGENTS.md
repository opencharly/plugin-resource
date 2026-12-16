# AGENTS.md — plugin-resource

Standalone plugin repo for the `resource` structural kind (`kind:resource`). The
plugin is a Go module at `candy/plugin-resource/` (module path
`github.com/opencharly/plugin-resource/candy/plugin-resource`); the root
`charly.yml` only declares `discover: candy` so the repo is a project and its
candy is scanned.

Canonical files:

- `candy/plugin-resource/charly.yml` — the `plugin-resource:` candy entity
  (`plugin:` block, `plan:` check).
- `candy/plugin-resource/plugin.go` — the kind server (`NewServer()` +
  `Resolve()` + `NewMeta()`).
- `candy/plugin-resource/resolve.go` — the de-type projection (`ResolvedResource`).
- `candy/plugin-resource/schema/resource.cue` — the gate def importing the
  contract's `#Resource`.
- `.github/workflows/tag-on-merge.yml` — the CalVer tag at every merge commit.
- `README.md` — user overview only; never agent guidance.

## Load these skills first (R0)

- `/charly-internals:plugin` — the plugin authoring reference: the `plugin:`
  block, the unified Provider model, the kind-decode seam, the per-plugin
  CUE-schema contract, placement. Load before touching the provider or schema.
- `/charly-image:layer` — the candy authoring surface the `plugin:` block
  extends.
- `/charly-internals:git-workflow` — before any git/PR action.

## Build / validate / test

- `go build ./...` in `candy/plugin-resource/` — compile the plugin module.
- `go test ./...` in `candy/plugin-resource/` — the plugin's Go tests.
- `charly box validate` at the repo root — the structural check (the candy +
  `plugin:` block, CUE schema).
- The merge gate is the **org-wide** `charly/pr-validator` (required check
  `validate / validate`, defined in `opencharly/.github`); this repo has **no**
  per-repo candy gate.
- There is no dedicated live bed: the entity decode is exercised by any
  box/deploy composing a `resource:` node.

## Modify this repo

- Edit the `plugin-resource:` candy entity, the Go source, and
  `schema/resource.cue` **together** — the schema imports the contract's
  `#Resource`, and `params/cue_types_gen.go` regenerates from it with
  `charly candy params plugin-resource`.
- The provider serves **both** placements (compiled-in or out-of-process); do not
  describe it as one or the other.

## Landing

- PR-only. Every change lands through a pull request; the org-required
  `charly/pr-validator` validates the diff and body and arms native auto-merge on
  PASS. Direct pushes to `main` are blocked.
- History is `git log`: one squash commit per PR, whose message is the PR title and
  body, at its CalVer tag.
- The authoritative rulebook is the umbrella `AGENTS.md` in
  `opencharly/opencharly` and `charly/AGENTS.md` in the charly repo. Do not
  restate its rules here.
