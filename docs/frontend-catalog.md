# Frontend component catalog

Use the [frontend guide](frontend-guide.md) for package boundaries and composition rules. This catalog points to shared APIs and examples.

| Component | Responsibility and package | Minimal API | Canonical example |
|---|---|---|---|
| Theme and typography | Semantic chrome colors and shared font roles in `internal/frontend/ui` | `ui.DefaultTheme`, `ui.DefaultFont`, `ui.LogFont`; sizes in `ui/typography.go` | `internal/smsengine/draw.go`, `internal/frontend/gallery/gallery.go` |
| Frame and panels | Window bars, margins, columns, inspector and rail geometry in `internal/frontend/ui` | `ui.LayoutFrame`, `ui.WorkspaceBody`, `ui.LayoutColumns`, `ui.PanelButtonBounds` | `internal/smsengine/shell.go`, `internal/smsengine/room.go` |
| Toolbar and buttons | Shared dimensions, orientation, button groups, Zoom and Grid placement in `internal/frontend/ui` | `ui.LayoutEditorToolbar`, `EditorToolbar`, `ToolButtonBounds`, `Theme.DrawCenteredButton`, `Theme.DrawIconButton`, `Theme.DrawGridButton` | `internal/smsengine/editor_toolbar.go`, `internal/romkit/tileeditor/layout.go` |
| Dropdown | Shared trigger, option rows, and rendering; the editor owns values and actions | `ui.NewDropdown`, `Trigger`, `Row`, `RowAt`, `Theme.DrawDropdownOption` | `internal/smsengine/workspace_log.go`, `internal/smsengine/room.go`, `internal/romkit/tileeditor/filter.go` |
| Checkbox and slider | Standard checkboxes and continuous or stepped slider drawing | `Theme.DrawCheckbox`, `ui.StepSlider`, `Theme.DrawStepSlider`, `Theme.DrawSlider` | `internal/smsengine/room_view.go`, `internal/romkit/soundeditor/draw.go` |
| Scrollbar and canvas scroll | Shared track/thumb geometry, drag capture, and wheel interpretation | `ui.LayoutScrollbar`, `Scrollbar.OffsetAt`, `ui.CanvasBars`, `ui.CanvasScroll`, `ui.CanvasWheel` | `internal/smsengine/log_text.go`, `internal/smsengine/actor_viewport.go` |
| Surface | Fixed logical editor surface fitted to a workspace and pointer conversion | `ui.FitSurface`, `Surface.Local` | `internal/smsengine/shell.go`, `internal/smsengine/workspace.go` |
| Dialog | Shared confirmation layout, focus actions, and drawing | `ui.ConfirmDialog.Request`, `Update`, `Theme.DrawConfirmDialog` | `internal/smsengine/workspace_dialog.go`, `internal/romkit/tileeditor/removal.go`, `internal/romkit/soundeditor/editor.go` |
| Status bar | Operation result plus persistent unsaved and playback indicators | `ui.StatusBar`, `Theme.DrawStatusBar`, `ui.StatusKind` | `internal/smsengine/workspace_log.go`, `internal/frontend/gallery/gallery.go` |
| Tile Editor modes | Shared standalone and workspace composition for the pixel canvas, room preview, Tile Set preview, contextual inspectors, and optional browsers | `tileeditor.Open`, `tileeditor.NewEmbedded`, `View.ButtonCatalog` | [Tile Editor mode YAML](../internal/romkit/tileeditor/ui/modes.yaml), [production samples](../internal/romkit/tileeditor/button_catalog.go) |
| Component Gallery | Interactive examples and native-size production button samples | `gallery.Run`, `ui.CaptureButtons` | `internal/frontend/gallery/gallery.go`, `internal/frontend/gallery/buttons.go`, `internal/smsengine/button_catalog.go` |

Open the gallery with `go run ./cmd/smsengine-gui gallery`. Its Controls Catalog exercises production controls; its Button Catalog captures the buttons as the editors draw them. Prefer those examples and the canonical references above over creating parallel implementations.
