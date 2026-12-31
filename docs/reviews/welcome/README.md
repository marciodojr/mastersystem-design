# SMS Engine Welcome

[Open the clickable proposal](preview.html) · [Current desktop flow](../../user-manual.md#start-sms-engine-from-a-desktop-package) · [Red Suns guide](../../guides/red-suns/README.md)

SMS Engine v1.25.0 opens Welcome on launch and from **Open folder** in an active workspace. **Start** and **Recent projects** are on the left. **Walkthroughs** on the right offers the Red Suns course and three short activities. The skyline, project illustrations, lesson summaries and release highlights are built into the app.

![The running desktop at 1160 × 820 with a saved Red Suns course and four recent projects.](images/implemented/welcome-1160.png)

[Compact desktop at 848 × 620](images/implemented/welcome-848.png) · [What’s new in the running app](images/implemented/release-848.png) · [First launch in the approved design](images/first-848.png)

## Two-game carousel

The [development build](../../milestones/177-verify-both-tutorials.md) replaces the single Red Suns feature and the separate Tidewatch link with one card and a manual selector. The maintainer chose both names and arrows. The following images show the packaged Linux desktop under Xvfb. The earlier captures above document the original Welcome layout.

![Red Suns selected at 1160 × 820. Both tutorial names appear beside Walkthroughs.](images/carousel-red.png)

![Tidewatch selected at 848 × 620. The lighthouse and setup button fit above the three shorter walkthroughs.](images/carousel-tide.png)

The new lighthouse illustration uses the existing banner dimensions. Switching leaves the project list and footer fixed. Tested pointer selection and keyboard wraparound at the compact size. Escape returns from the lesson list to the selected card. [Watch setup and Build & Play](../../guides/tidewatch/images/welcome.gif).

## Project icons

[Browse all 256 icons](project-icons.md). The desktop adds **Change icon** to project creation, opening and copying. The picker keeps eight rows visible at both sizes. [Hover at 1160 × 820](images/icons/hover-1160.png) shows the name of the icon under the pointer. [Keyboard and pointer selection at 848 × 620](images/icons/page-1.png) keeps the chosen icon in the footer. Select the [picture on Welcome](images/icons/recent-1160.png) to change a saved icon or [choose a first icon in View all](images/icons/choose-848.png). The pencil and tooltip identify the editable area. **Use icon** saves immediately and keeps the current list in view.

## Try the proposal

Open **preview.html** in a browser with its neighboring files intact. The controls above the window belong to the review. **Current** shows the released app on first launch. **Proposal** uses sample folders in memory. **Reset** restores the selected scenario. Links marked ↗ open the course website or GitHub release in your browser. Everything else works offline.

| Scenario | What to try |
|---|---|
| [First launch](images/first-848.png) | Choose **New project**, give it a name and **Browse**. Check the [destination](images/new-848.png) before creating it. Try **Open project** on an empty folder. Creation needs a separate choice. |
| Recent projects | Open a game directly. **View all** includes a second Star Patrol in a different folder. Select the archived one to try locating a missing project. |
| [Course set up](images/course-1160.png) | **Open Practice** continues your work. Use **… → Imports** to try a published asset or **… → Recover a checkpoint** to open a fresh practice copy. Select the illustrated scene for all seven lessons. |
| [Unsaved changes](images/discard-848.png) | Choose another project and cancel the switch. **Return to Practice** keeps the active session. **Save a project copy** explains why unsaved drafts must be finished first. |

The prototype stops at the editor handoff. It never reads a project directory, launches the editor or writes course data. The project names, icons and folder picker are examples. The original prototype predates the desktop icon picker. The earlier v1.24.0 packages use the centered list.

## What’s new

The [v1.25.0 release notes](../../releases/v1.25.0.md) covers project shortcuts, Red Suns and short walkthroughs. The [running app](images/implemented/release-848.png) reads the summary offline. **Full release notes** opens the [versioned GitHub release](https://github.com/marciodojr/mastersystem-design/releases/tag/v1.25.0). **Downloads** opens the [installation page](https://omg.xyz.br/install.html). Escape closes the summary and restores focus.

The original [wide](images/release-1160.png) and [compact](images/release-848.png) mockups used [v1.24.0 · Escape the Red Suns](../../releases/v1.24.0.md), the current release when the design was reviewed.

## Screen and controls

| Window | Released first launch | Proposal |
|---|---|---|
| 1160 × 820 | [Centered list](images/before-1160.png) | [Welcome](images/welcome-1160.png) |
| 848 × 620 | [Centered list](images/before-848.png) | [Welcome](images/welcome-848.png) |

![Compact Welcome page with both project actions, recent folders, illustrated links and keyboard hints visible.](images/welcome-848.png)

- **Start** keeps New project and Open project side by side. The latter opens the existing folder picker. Retain the **Open folder** entry in an active workspace so returning users and the current course can still find it.
- **Recent projects** puts the four newest folders one click away. Show the name and path separately. Give long paths an ellipsis and reveal the full path on hover or keyboard focus. **View all** appears after four entries and scrolls up to the existing limit of twelve. The desktop uses the saved icon. A folder without one gets a temporary illustration. Select the picture to edit it or the name to open the game.
- **Walkthroughs** keeps course setup local and prominent. The card title and landscape open the lesson index. Its colored button sets up Red Suns or opens Practice. The three smaller cards preview specific activities and link to the corresponding full lessons in [Tiles](../../guides/red-suns/02-tiles.md), [Sprites](../../guides/red-suns/04-sprites-and-animations.md) and [Sound](../../guides/red-suns/06-sounds.md). Keep full instructions, GIFs and audio in the existing guide. No progress tracking or network access on launch.
- **Artwork** uses a dark background, light type, blue for project actions and peach for the course. Every icon has a text label or accessible name. Bake the [pixel illustrations](art.js) into static assets for the desktop and draw at the chosen scale with nearest-neighbor sampling. The header, wordmark and controls shrink together at minimum width. Both columns and the footer stay visible. Only long lists and dialog content scroll.
- **Keyboard** starts on New project. Tab and Shift+Tab visit actions, arrows move between neighboring targets, and Enter activates the focused control. A dialog owns focus until it closes. Escape backs out, returns to an open game or offers Quit on initial launch. Keep text editing keys in the name field. Preserve a visible focus ring and use the same bounds for drawing, hover and activation.

## Desktop implementation

The [shell manifest](../../../internal/smsengine/gui/editor/shell/ui/workspace.yaml) still routes `project.open_folder` through the existing workspace. The [Welcome layout](../../../internal/smsengine/gui/editor/welcome_layout.go) supplies rectangles for drawing, hit testing and keyboard navigation. Shared text inputs, hints and confirmations use the [frontend controls](../../frontend-catalog.md#component-apis). The desktop reads [compiled labels and release data](../../../internal/smsengine/gui/editor/shell/ui/dialogs.yaml) and [embedded pixel art](../../../internal/smsengine/gui/editor/shell/welcome/).

The [Welcome actions](../../../internal/smsengine/gui/editor/welcome.go) reuse [project creation and switching](../../../internal/smsengine/gui/editor/project_hub.go). [Desktop storage](../../../internal/smsengine/gui/editor/project/desktop.go) owns the recent list, course path and Practice shortcuts. The direct folder picker remains available when a project is launched from the command line.

The [interaction tests](../../../internal/smsengine/gui/editor/welcome_test.go) cover layout, keyboard navigation, missing folders, a failed browser launch, cancelled recovery and a failed switch with a loaded game. The [desktop course tests](../../../internal/smsengine/gui/editor/desktop_course_test.go) cover setup, recovery and project copies.

## Review checks

Ran the Linux desktop under Xvfb with isolated project folders. Captured both sizes and checked the proportions at 1280 × 720, 1440 × 620 and 1920 × 1080. Opened the complete game, started the flight and returned to Cinder from Welcome. Created a new project by keyboard, painted a pixel and cancelled a switch. The pixel survived and no destination was created. Created a course, switched to Imports and back, recovered a lesson, restarted the application and opened a saved copy. The [guide](../../guides/red-suns/README.md) and [Sprites lesson](../../guides/red-suns/04-sprites-and-animations.md) include the updated recordings. A local test launcher recorded all fourteen browser actions. With no launcher available, the desktop displayed the address and returned focus on Escape. The packaged preview shows v1.25.0 and links to the notes for that branch.

Captured the released Linux app under Xvfb with a fresh home directory. Checked the proposal in Chrome from disk at 1160 × 820 and from localhost at 848 × 620. Tested both window switches, button hit areas, keyboard navigation, empty and missing folders, invalid and duplicate names, long names, copy, course setup and resume, all six recovery points, all twelve recent rows, walkthrough links and both decisions at the discard prompt. Verified that the release panel fits both sizes, opens with the mouse or Enter and returns focus on Escape. Checked both link destinations. The mockup made no external requests during these checks.
