# Dotnote — agent guide

Dotnote is a local-first Markdown notes app for Linux and Windows, built with Go, Vue 3 and Wails.

- Hexagonal backend in `internal/`; reference: `/home/tapia/Workspace/practiq/auth-api-be`.
- Layered frontend in `frontend/src`; reference: `/home/tapia/Workspace/practiq/practiq-fe`.
- Non-obvious runtime constraints live in `docs/backend.md`, `docs/wails.md`, `docs/editor.md`, `docs/preview.md`, and `docs/platforms.md`.

## Non-negotiable rules

- **No comments in code.** This applies to Go, TS, Vue templates/scripts, and CSS, enforced by `make check-arch`. Express intent with explicit names, small functions, and types; put non-obvious rationale in `docs/` or in the commit message. Only these are allowed:
  - tool directives (`//go:generate`, `//go:build`, `//go:embed`, `//nolint`, `/// <reference>`);
  - the cgo preamble before `import "C"`, which is C source;
  - `Code generated ... DO NOT EDIT` markers;
  - required legal notices.
- **Production Go files stay within 200 lines**, enforced by `make check-arch`. Test files, `mocks/` and generated files are exempt. Keep functions under about 100 lines; this is a guide, not a check. Split a file into siblings of the same package named after one responsibility. Parts of `output_types.go`, `<domain>_api.go` and `<domain>_requests.go` keep that prefix and add a suffix (`output_types_search.go`, `library_api_notebooks.go`), and in operating system pairs the suffix goes before the system (`portal_linux.go`). Interfaces with `//go:generate mockgen -source=` stay in their file.
- The current UI is the visual reference: do not redesign it unless a change asks for it.
- Never read or write `~/.config/Dotnote` in tests or manual verification; always pass a temporary profile (`--user-data-dir <tempdir>`).
- `library.sqlite` is the canonical source: do not change its schema without a backwards-compatible migration.
- UI and error texts are in English.
- Operating system differences live in `*_linux.go` / `*_windows.go` pairs, never in `internal/domain` or `internal/usecases` and never as `runtime.GOOS` branches.

## Order for building a feature

1. Domain entity, value types, and receiver methods (`internal/domain`)
2. Error in the catalog (`internal/platform/errors/mappings/<domain>.go`)
3. Repository or integration port + persistence DTOs (`internal/adapters/datasources`, `internal/adapters/integrations`)
4. Use case + explicit Input/Output DTOs (`internal/usecases/<domain>/<operation>.go`, `output_types.go`)
5. Entry-point DTOs and binding (`internal/adapters/wails/<domain>_requests.go`, `<domain>_api.go`), then `wails generate module`
6. Shared frontend types (`frontend/src/types/<domain>.ts`)
7. Service (`frontend/src/services/<domain>/<domain>Service.ts`)
8. Store (`frontend/src/stores/<domain>Store.ts`)
9. Composable (`frontend/src/composables/use<Domain>.ts`)
10. Component contract (`Component.types.ts`) and component/view (`Component.vue`)
11. Tests for every layer and `make check-arch`

## Backend

### Layout

| Package | Holds |
|---|---|
| `internal/domain` | pure Go entities, value types, patch structs, sentinel errors, and receiver methods |
| `internal/platform/errors/mappings` | the error catalog, one file per domain |
| `internal/platform/utils` | generic Go helpers (`Pointer`, `ClonePointer`, `SameValue`, `Contains`) |
| `internal/adapters/datasources` | persistence ports, SQLite/filesystem codecs, embedded seed/template catalogs; `repositories.Repositories` groups ports |
| `internal/adapters/integrations` | HTTP, Unix sockets, keyring, PDF, and desktop ports |
| `internal/platform/appcontext` | profile-scoped dependency container (`Repositories`, `Integrations`, `Config`) |
| `internal/platform/bootstrap` | the composition root |
| `internal/usecases/<domain>` | one file per operation + `output_types.go` DTOs and mappers |
| `internal/usecases/<domain>/engine` | stateful coordinators that outlive a single call (folder sync, agent bridge, AI, automatic backups) |
| `internal/adapters/wails`, `httpapi`, `mcpserver` | thin transport adapters with their own request DTOs |

### Domain rules (`internal/domain`)

- **Only `.go` files** live in `internal/domain` (and `internal/usecases`). Embedded JSON catalogs, SQL, or seed data belong in `internal/adapters/datasources/<domain>` (for example `datasources/templates`).
- **Pure standard library only:** no `encoding/json`, `database/sql`, `os`, `net`, `net/http`, `path/filepath`, external packages, or `internal/*` imports.
- **Zero serialization tags:** domain structs never declare `json:`, `db:`, `yaml:`, or `sql:` struct tags.
- **Behavior on receivers:** business rules, invariants, cloning, normalization, and state transitions are methods on domain types (`(n *Note) MoveTo(...)`, `(s NoteStatus) Valid()`, `(l *Library) Clone()`), alongside entity constructors (`NewWorkspaceSettings()`) and sentinel errors. Generic pointer/slice helpers belong in `internal/platform/utils`.
- **Typed partial updates:** partial mutations use `Optional[T]{Set bool, Value *T}` and `*Patch` structs validated and applied via receiver methods (`(s *WorkspaceSettings) ApplyPatch(patch)`).

`internal/domain/status.go`

```go
package domain

type NoteStatus string

const (
	NoteStatusActive    NoteStatus = "Active"
	NoteStatusOnHold    NoteStatus = "On hold"
	NoteStatusCompleted NoteStatus = "Completed"
	NoteStatusDropped   NoteStatus = "Dropped"
)

func (s NoteStatus) Valid() bool {
	switch s {
	case NoteStatusActive, NoteStatusOnHold, NoteStatusCompleted, NoteStatusDropped:
		return true
	}
	return false
}
```

### DTO boundaries across layers

Domain structs cross internal Go calls between repositories and use cases, never serialization boundaries:

1. **Persistence / integration DTOs (`internal/adapters/datasources/**`, `internal/adapters/integrations/**`):** each adapter defines private or package-scoped wire structs with `json:` tags (`libraryformat`, `profilefiles`, `aisettings`, `agentsettings`, `foldersync`, `backupfiles`, `localapisettings`) and maps to/from `domain.*`. Adapters never import `internal/usecases`.
2. **Use case DTOs (`internal/usecases/<domain>`):** each operation declares a plain Go `XInput` (no `json:` tags) and `XOutput{Data XOutputData \`json:"data"\`}`. `output_types.go` declares explicit `*OutputData` structs with `json:` tags and `toXOutputData` mappers—never `type XOutputData domain.X` aliases, which would expose untagged domain fields.
3. **Entry-point DTOs (`internal/adapters/wails`, `internal/adapters/httpapi`, `internal/adapters/mcpserver`):** each Wails method or HTTP handler defines its own `*Request` struct with `json:` tags, maps fields explicitly to `XInput`, and returns the use case `*Output` through `respond` (or HTTP mapper) without exposing `domain.*`.

### Errors

The code has the form `{domain}:{action}:{type}`. `define` builds it from the kind (`invalid`, `unauthorized`, `forbidden`, `locked`, `not-found`, `conflict`, `internal`), which also determines the HTTP status in `httpapi`. A test rejects duplicate codes. Messages are in English and never leak filesystem paths, keys, or note text.

`internal/platform/errors/mappings/note.go`

```go
var (
	NoteUpdateConflictError = define("note:update", KindConflict, "This note changed elsewhere. Reload it before saving.")
	NoteStatusInvalidError  = define("note:status", KindInvalid, "Choose a valid status.")
)
```

Build errors with `apperrors.NewApplicationError(details, cause)`, or `apperrors.Wrap(fallback, err)` when `err` may already be an `ApplicationError`.

### Repository

- Declare the `Repository` interface and `*FilterOptions` in `repository.go` with `//go:generate mockgen`, and implement one method per file.
- `ctx` is the first parameter; SQL calls use `*Context` methods and `?` placeholders.
- Return domain entities (`nil, nil` when not found), encode/decode via datasource codecs (`libraryformat`), and serialize read-modify-write mutations through `UpdateLibrary`.

`internal/adapters/datasources/repositories/library/repository.go`

```go
//go:generate mockgen -source=repository.go -destination=mocks/repository_mock.go -package=mocks

type (
	Repository interface {
		GetLibrary(context.Context) (*domain.Library, error)
		SaveLibrary(context.Context, *domain.Library) error
		UpdateLibrary(context.Context, func(*domain.Library) (bool, error)) error
		Initialize(context.Context, *domain.Library) error
		GetNote(context.Context, GetNoteFilterOptions) (*domain.Note, error)
		ListNotes(context.Context, ListNotesFilterOptions) ([]domain.Note, error)
	}
)
```

`internal/adapters/datasources/repositories/library/get_note.go`

```go
func (r *repository) GetNote(ctx context.Context, filters GetNoteFilterOptions) (*domain.Note, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return nil, err
	}
	var raw []byte
	if err := r.db.QueryRowContext(ctx, `SELECT note_json FROM notes WHERE id=?`, filters.ID).Scan(&raw); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	var note domain.Note
	if err := libraryformat.UnmarshalNote(raw, &note); err != nil {
		return nil, err
	}
	return &note, nil
}
```

### Use case

One file per operation containing its `XUsecase` interface, `XInput`, `XOutput`, `NewXUsecase` constructor, and `//go:generate mockgen`. Outputs are built by the mappers in `output_types.go`. Obtain dependencies from `appcontext.Factory`; never open sockets, build HTTP clients, or call `os` file I/O directly in `internal/usecases`. Register the operation in the domain's `usecases.go` and in `internal/usecases/usecases.go`.

`internal/usecases/library/set_note_status.go`

```go
//go:generate mockgen -source=set_note_status.go -destination=mocks/set_note_status_mock.go -package=mocks

type (
	SetNoteStatusUsecase interface {
		Execute(context.Context, SetNoteStatusInput) (*SetNoteStatusOutput, apperrors.ApplicationError)
	}

	setNoteStatusUsecase struct {
		contextFactory appcontext.Factory
	}

	SetNoteStatusInput struct {
		NoteID string
		Status string
	}

	SetNoteStatusOutput struct {
		Data NoteOutputData `json:"data"`
	}
)

func NewSetNoteStatusUsecase(contextFactory appcontext.Factory) SetNoteStatusUsecase {
	return &setNoteStatusUsecase{contextFactory: contextFactory}
}

func (u *setNoteStatusUsecase) Execute(ctx context.Context, input SetNoteStatusInput) (*SetNoteStatusOutput, apperrors.ApplicationError) {
	status := domain.NoteStatus(input.Status)
	if !status.Valid() {
		return nil, apperrors.NewApplicationError(mappings.NoteStatusInvalidError, nil)
	}
	note, err := mutateNote(ctx, u.contextFactory(), input.NoteID, func(note *domain.Note, now time.Time) apperrors.ApplicationError {
		note.Status = status
		note.UpdatedAt = millis(now)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &SetNoteStatusOutput{Data: toNoteOutputData(*note)}, nil
}
```

`internal/usecases/library/output_types.go`

```go
type NotebookOutputData struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	ParentID *string  `json:"parentId"`
	Icon     *string  `json:"icon,omitempty"`
	Order    *float64 `json:"order,omitempty"`
}

func toNotebookOutputData(book domain.Notebook) NotebookOutputData {
	return NotebookOutputData{
		ID:       book.ID,
		Name:     book.Name,
		ParentID: book.ParentID,
		Icon:     book.Icon,
		Order:    book.Order,
	}
}
```

### Wails binding

Each binding accepts one `*Request` struct from `<domain>_requests.go`, maps it field by field to the use case `*Input`, and delegates via `respond`, which checks profile lock access, logs application errors, and serializes failures as `{code,message}` JSON and successes as `{data}`.

`internal/adapters/wails/library_requests.go`

```go
type SetNoteStatusRequest struct {
	NoteID string `json:"id"`
	Status string `json:"status"`
}
```

`internal/adapters/wails/library_api.go`

```go
func (a *LibraryAPI) SetNoteStatus(request SetNoteStatusRequest) (*library.SetNoteStatusOutput, error) {
	return respond(a.access, func(ctx context.Context) (*library.SetNoteStatusOutput, apperrors.ApplicationError) {
		return a.usecases.SetNoteStatus.Execute(ctx, library.SetNoteStatusInput{NoteID: request.NoteID, Status: request.Status})
	})
}
```

HTTP endpoints follow the same pattern in `internal/adapters/httpapi/handlers/<domain>/<operation>.go`.

### Backend tests & helpers

- Write table-driven tests using a `map[string]struct{...}` of named cases and `testify`.
- Test use cases and bindings with `mockgen` mocks (`make gen-mocks` must leave zero `git diff`); test SQLite repositories against a real SQLite DB in `t.TempDir()`.
- Put generic utilities in `internal/platform/utils` without duplicating helpers across packages, and write user files atomically through `internal/platform/fsutil`.

## Frontend

### Mandatory flow & layer rules

```text
service -> Pinia store -> composable -> component/view
```

`scripts/check-arch.mjs` enforces every boundary below:

- **File size:**
  - A `.ts`, `.vue` or `.css` file in `frontend/src` has at most 200 lines, enforced by `scripts/check-file-size.mjs` in `make check-arch`. Keep functions under about 100 lines; this is a guide, not a check.
  - A large stylesheet becomes an index of `@import` over contiguous slices of the original, numbered in import order, so rules never change place in the cascade.
  - A template section moves to a child component in the same folder without new wrapper elements, keeping ids, classes, `aria-*` and texts. The child uses composables and UI stores itself; state shared with the parent goes through props and emits declared in its `.types.ts`.
  - Splitting keeps the contract: services, stores and composables are assembled from parts and expose the same keys. Helpers receive the store or refs as parameters, keep no module state and never return a store.

- **Types (`src/types/<domain>.ts` & `Component.types.ts`):**
  - All shared frontend types live in `src/types/<domain>.ts`. `services/`, `stores/`, `composables/`, and `utils/` never export shared types (only `export type XService = typeof xService` in services).
  - Every component using `defineProps`, `defineEmits`, or `defineExpose` declares `Props`, `Emits`, and `Expose` in a sibling `Component.types.ts` imported with `import type`—never inline type literals or runtime array arguments.
  - Never use `any`.
- **Service (`src/services/<domain>/<domain>Service.ts`):**
  - Pure transport layer: the **only** layer allowed to import `wailsjs/go/**`, `wailsjs/runtime/**`, or access `window.go` / `window.runtime`.
  - Maps generated Wails DTOs (`output.data`) to `src/types/<domain>.ts` and normalizes `null` slices to `[]`.
  - Holds no state and never touches the DOM (`document`, `localStorage`, `innerWidth`/`innerHeight`). Client-side DOM/HTML/SVG/KaTeX/Mermaid rendering belongs in `src/preview/` or `src/editor/`, never in `src/services/`.
- **Store (`src/stores/<domain>Store.ts`):**
  - One aggregate per store, declared as an injected factory: `export const useXStore = (service: XService) => defineStore('x', () => { ... })`.
  - Imports `XService` with `import type` only—never value-imports a service, never touches DOM globals (`document`, `window`, `navigator`, `localStorage`, `innerWidth`, `innerHeight`), never emits UI notices, and never mutates other stores.
- **Composable (`src/composables/use<Domain>.ts`):**
  - Wires the concrete service into its store (`const store = useXStore(xService)()`), exposes reactive state via `storeToRefs(store)` plus named action functions, **never returns a raw store instance**, and has **zero mutable module-level state** (`let`/`var` at module scope is forbidden).
  - Sole layer that translates results into notices on `uiStore`: errors always set `ui.error = errorMessage(error)`; success notices (`ui.notice`) are emitted only for explicit feedback actions (publish, export, backup, import), never routine edits.
- **Component / View (`src/components/**`, `src/views/**`, `src/layouts/**`):**
  - Uses `<script setup lang="ts">` with blocks ordered `<script>`, `<template>`, `<style>`.
  - Consumes only composables (and UI-only stores such as `uiStore`/`modalStore` where appropriate); never imports `services/` or `wailsjs/`.
  - Keeps transient UI state (open menus, form drafts, temporary selection) local without duplicating store state into local `ref`s.

### Service

```ts
import { MoveNote, ListNotes } from '../../../wailsjs/go/wailsadapter/LibraryAPI'
import { EventsOn } from '../../../wailsjs/runtime/runtime'
import type { Note } from '../../types/library'

export const libraryService = {
  listNotes: async (notebookId: string | null): Promise<Note[]> =>
    ((await ListNotes({ notebookId: notebookId ?? '' })).data ?? []).map(toNote),
  moveNote: async (noteId: string, notebookId: string | null): Promise<Note> =>
    toNote((await MoveNote({ noteId, notebookId: notebookId ?? '' })).data),
  onChanged: (callback: () => void): (() => void) => EventsOn('library:changed', callback),
}

export type LibraryService = typeof libraryService
```

### Store

```ts
import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { LibraryService } from '../services/library/libraryService'
import type { Note } from '../types/library'

export const useNoteStore = (service: LibraryService) =>
  defineStore('notes', () => {
    const notes = ref<Note[]>([])
    const loading = ref(false)

    async function moveNote(noteId: string, notebookId: string | null) {
      loading.value = true
      try {
        const moved = await service.moveNote(noteId, notebookId)
        notes.value = notes.value.map((note) => (note.id === noteId ? moved : note))
        return moved
      } finally {
        loading.value = false
      }
    }

    function reset() {
      notes.value = []
    }

    return { notes, loading, moveNote, reset }
  })
```

### Composable

```ts
import { storeToRefs } from 'pinia'
import { libraryService } from '../services/library/libraryService'
import { useNoteStore } from '../stores/noteStore'
import { useUiStore } from '../stores/uiStore'
import { errorMessage } from '../utils/errors'

export function useNotes() {
  const ui = useUiStore()
  const store = useNoteStore(libraryService)()
  const { notes, loading } = storeToRefs(store)

  async function moveNote(noteId: string, notebookId: string | null) {
    try {
      return await store.moveNote(noteId, notebookId)
    } catch (error) {
      ui.error = errorMessage(error)
      throw error
    }
  }

  return { notes, loading, moveNote, reset: store.reset }
}
```

### Component

`MoveNoteButton.types.ts`

```ts
import type { Note, Notebook } from '../../types/library'

export type MoveNoteButtonProps = {
  note: Note
  notebooks: Notebook[]
}

export type MoveNoteButtonEmits = {
  moved: [notebookId: string | null]
}
```

`MoveNoteButton.vue`

```vue
<script setup lang="ts">
import { computed } from 'vue'
import { useNotes } from '../../composables/useNotes'
import { notebookMenuItems } from '../../utils/notebookItems'
import DnDropdown from '../common/DnDropdown.vue'
import type { MoveNoteButtonEmits, MoveNoteButtonProps } from './MoveNoteButton.types'

const props = defineProps<MoveNoteButtonProps>()
const emit = defineEmits<MoveNoteButtonEmits>()
const { moveNote } = useNotes()

const items = computed(() => notebookMenuItems(props.notebooks, { root: 'Unfiled' }))

async function move(notebookId: string) {
  await moveNote(props.note.id, notebookId || null)
  emit('moved', notebookId || null)
}
</script>

<template>
  <DnDropdown
    label="Move note"
    :value="note.notebookId ?? ''"
    :items="items"
    display-label="Move to…"
    search-placeholder="Search notebooks..."
    empty-label="No notebooks found"
    @change="move"
  />
</template>
```

### Existing UI & testing conventions

- Reuse `DnDropdown`/`DnMenu` (with `notebookMenuItems`, `search-placeholder="Search notebooks..."`, and `empty-label="No notebooks found"` for notebooks), `DnActionMenu` for action menus, `ModalForm` for dialogs, `UiIcon` for icons, and CSS variables from `styles/themes.css` (never hardcode theme colors).
- UI checks run in Playwright against a `window.go` stub (`frontend/scripts/check-*.mjs`). Update the stubs in the same commit whenever a Wails binding signature changes.
- Test-only hooks live in `frontend/src/testing/` behind `import.meta.env.VITE_CAPTURE_HOOKS === '1'` so production builds (`npm run build` with `emptyOutDir: true`) never emit hook chunks into `frontend/dist/assets`.

## Commands

```sh
make test                         # go test ./...
make gen-mocks                    # go generate ./... (must leave no git diff)
make check-arch                   # frontend & Go layer rules, file size, 0 comments in TS/Vue/CSS/Go, go vet, archtest
make check-windows                # go vet for the Windows build
cd frontend && npm run build      # vue-tsc --noEmit && vite build
cd frontend && npm run format:check
cd frontend && npm run test:modal # plus test:services, test:agent, test:editor, test:table, test:slash, test:images, test:external, test:narrow, test:remote, test:preview, test:vim
wails generate module             # regenerate frontend/wailsjs after changing bindings
./install.sh                      # local build and install
```

Before closing any task, `make test`, `make check-arch`, `npm run build`, `npm run format:check`, and the `test:*` suites for touched areas must all be green.

## Releases

Do not choose a version or cut a release without an explicit request from the maintainer. When requested:

1. In `CHANGELOG.md`, move the entries under `[Unreleased]` into a new `## [X.Y.Z] - YYYY-MM-DD` section and leave an empty `[Unreleased]` above it. `node scripts/release-notes.mjs X.Y.Z` must print the notes.
2. Commit the changelog and merge it into `main`.
3. Tag that commit on `main` and push only the tag:

   ```sh
   git tag vX.Y.Z
   git push origin vX.Y.Z
   ```

Pushing a `v*` tag runs `.github/workflows/release.yml`: it repeats the CI checks, builds the binaries with that version and publishes them with `SHA256SUMS`. Nothing is published if a check or build fails. A tag with a suffix (`vX.Y.Z-rc.1`) is published as a prerelease, which `install.sh` does not pick up unless `DOTNOTE_VERSION` names it.

## CI

`.github/workflows/ci.yml` runs on every pull request to `main`, on every push to `main` and when `release.yml` calls it for a tag. A push that only changes Markdown or `docs/` does not start it, except under `testdata/`, where Markdown files are test inputs. Pull requests always run it, even for documentation, because `main` requires the `linux` and `windows` checks and the approval of the code owner. The maintainer can push to `main` directly: run every check in [Commands](#commands) first. The Linux job builds on `ubuntu-22.04` so the binary keeps working with glibc 2.35. The Windows job runs on `windows-latest` and also tests `install.ps1` with Windows PowerShell and PowerShell 7. Go tests and `test:*` suites run through `.github/scripts/run-and-report.sh`, which copies the failing output to the job summary. Both upload the files a release publishes, and a release needs both to pass. Third-party actions are pinned by commit SHA and updated by Dependabot. The frontend tests use the Chromium of `playwright-core@1.66.0`: with the Chromium of 1.66.1, `test:remote` counts two image requests instead of one.

