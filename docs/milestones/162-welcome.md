# 162 · SMS Engine Welcome screen

[v1.25.0 roadmap](../roadmaps/v1.25.0.md) · [Approved design and desktop captures](../reviews/welcome/README.md) · [Release notes](../releases/v1.25.0.md)

**Complete.** This retrospective record covers the Welcome screen and the course instructions that use it. The baseline was the [v1.24.0 project chooser and desktop course](161-desktop-course.md#published-downloads).

## Implementation

[Welcome](../../internal/smsengine/gui/editor/welcome.go) uses the existing [project actions](../../internal/smsengine/gui/editor/project_hub.go) and [desktop storage](../../internal/smsengine/gui/editor/project/desktop.go). The [layout](../../internal/smsengine/gui/editor/welcome_layout.go) supplies the bounds for keyboard navigation, painting and clicks. The [icon picker](../reviews/welcome/project-icons.md) uses four pages of eight categories with eight icons per row. New projects, opening a folder and copying a game share the picker. These forms hold a draft until confirmation. The picture beside each recent project opens the same picker. **Use icon** saves directly to the selected folder and refreshes its picture without switching projects or reordering shortcuts. The [desktop metadata file](../../internal/smsengine/gui/editor/project/icon.go) stores a permanent slot beside the game manifest. Welcome uses cached slots for recent rows and a fallback for older folders.

The [shell manifest](../../internal/smsengine/gui/editor/shell/ui/dialogs.yaml) supplies the release details, highlights and lesson destinations. An empty release date identifies a preview and sends **Full release notes** to the notes on the version branch. A dated build opens its GitHub release. The installed summary needs no connection.

## Verification

| Check | Observed result |
|---|---|
| Layout | Captured [1160 × 820](../reviews/welcome/images/implemented/welcome-1160.png), [848 × 620](../reviews/welcome/images/implemented/welcome-848.png) and the [compact release panel](../reviews/welcome/images/implemented/release-848.png). Also checked short and wide windows. |
| Project icons | [Picker tests](../../internal/smsengine/gui/editor/welcome_icons_test.go) checked all 256 selections and distinct images, keyboard paging, cancellation, importing and copying. Under Xvfb, selected [Yellow star](../reviews/welcome/images/icons/hover-1160.png), moved the folder, reopened it and verified the [same picture after restart](../reviews/welcome/images/icons/recent-1160.png). Checked all four pages at 848 × 620. |
| Edit recent icons | Changed a saved icon on [Welcome](../reviews/welcome/images/icons/recent-1160.png) and assigned a first icon in [View all](../reviews/welcome/images/icons/choose-848.png). Tests cover an active game with unsaved edits, scrolling, keyboard focus after resizing, cancellation, restart, and retry when a project moves during an edit. |
| Project safety | Created a named project by keyboard, painted a pixel and cancelled a switch. The edit survived and the destination was absent. The [Welcome tests](../../internal/smsengine/gui/editor/welcome_test.go) cover a failed switch with a loaded game, missing folders, a double click, resize with twelve recent entries and a final character arriving with Enter. |
| Course | Opened the complete game, flew to Cinder and returned to the paused game. Created Practice, switched to Imports, recovered a checkpoint, restarted and opened the saved copy. Updated [Play first, setup and recovery](../guides/red-suns/README.md) and [copying a project](../guides/red-suns/04-sprites-and-animations.md) with labelled controls. |
| Links | A local launcher recorded the seven lesson addresses, three walkthrough links, Play first, Documentation, notes and Downloads. Without a launcher, the editor displayed the address and restored focus on Escape. |
| Package | The [Linux packaging check](../../internal/release/package.py) extracted the v1.25.0 candidate, matched all 215 library files and reproduced the reference Red Suns cartridge with an empty tool search path. |
| Integration | Generated UI check, Go tests, vet, both command builds and the Windows x64 cross-build passed. The [website checks](../../CONTRIBUTING.md#preview-the-course-website) built twelve pages and matched the course text and media against Markdown. |

Desktop interaction used Linux under Xvfb with software rendering and isolated home directories. Native Windows and macOS sessions, physical audio and a new reader run were not tested here. The [publication workflow](../../CONTRIBUTING.md#separate-release-and-pages-publication) remains separate.
