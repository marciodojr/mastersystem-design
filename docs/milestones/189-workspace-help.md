# Workspace tutorials · Milestones 189–191

[v1.29.0 roadmap](../roadmaps/v1.29.0.md) · [Help controls](../user-manual.md#workspace-help) · [Written instructions and GIFs](../guides/workspace-help/README.md)

## 189. First visits

Built on the [Welcome screen](162-welcome.md). The [workspace](../../internal/smsengine/gui/editor/workspace_help.go) shows a task list on first entry. Dismissing the guide records the tab ID under the user's SMS Engine configuration directory. If the directory is unwritable, the in-memory visit lasts for the session. A direct course launch in Emulator leaves Palettes unseen.

The [interaction tests](../../internal/smsengine/gui/editor/workspace_help_test.go) exercise Welcome project opens, direct opens, all eight tab buttons, Skip, Enter, Escape, the close button, Help and F1. They check a second project with the same preferences, an unwritable directory, an unsaved tile edit with Undo and Redo, an unfinished sprite name and an unchanged manifest. At both window sizes the guide fits, and the Help button leaves room for desktop actions.

In the running editor, dismissing Tiles and Palettes and opening a different copy in a new process went straight to both editors. Sprites still opened its first-visit guide. During an active Pickup Room session, Down selected a help task without moving the player. After returning to the game, Down moved the player. A manually paused game stayed paused across Help.

## 190. Draw a tile

The [first recording](../guides/workspace-help/draw-tile.gif) shows Pencil strokes forming a heart on a new sheet in a copy of [Pickup Room](../../romkit/examples/gopickuproom/). The last stroke disappears on Undo and returns on Redo. Save keeps the drawing.

The [viewer](../../internal/smsengine/gui/editor/help_gif.go) decodes the selected recording only. It composites partial frames and honors the frame delays. The playback test advances through every frame, checks that a paused clip stays put and compares the first frame after each loop. Replay returns to the selected step. Escape returns from the enlarged illustration to the article and from the article to its task. A missing recording leaves the text and related links available.

## 191. All eight workspaces

The [navigation manifest](../../internal/smsengine/gui/editor/shell/ui/navigation.yaml) supplies the step summaries and article folder names. The [embedded files](../guides/workspace.go) reuse 15 recordings from the Red Suns course and add nine from disposable copies of Pickup Room. Eight generated illustrations introduce the workspaces. The error example used a copy with a missing source file. The older recordings predate the Help button and the new tab order. The updated [Create a palette recording](../guides/workspace-help/create-palette.gif) shows the plus button above the cards.

Every guide opens with a Basics tutorial followed by three practical tasks. [Palette basics](../guides/workspace-help/palette-intro.gif) compares two color schemes for the same dinosaur. The [other illustrations](../guides/workspace-help/basics.go) follow a coin from the tile grid to a running game, then show how to interpret build messages. Each article opens at its own frame.

With a fresh configuration, the running editor selected Basics on the first visit to every tab. The [Tiles article at 1160 × 820](../images/frontend/tile-basics-1160.png) pairs ink numbers with the pixels of the coin. The [Maps menu at 848 × 620](../images/frontend/workspace-help-848.png) keeps all four choices visible. Checked one article per workspace, then reopened Logs with F1. Rebuilding the eight illustrations left the original palette comparison byte-for-byte unchanged.

| Workspace | Introduction | Task 1 | Task 2 | Task 3 |
|---|---|---|---|---|
| [Palettes](../guides/workspace-help/README.md#palettes) | [Palette basics](../guides/workspace-help/palette-intro.gif) | Create a palette | Assign a game slot | Copy a palette |
| [Tiles](../guides/workspace-help/README.md#tiles) | [Tile basics](../guides/workspace-help/tile-intro.gif) | Draw a tile | Import a Tile Set | Create a group |
| [Sprites](../guides/workspace-help/README.md#sprites) | [Sprite basics](../guides/workspace-help/sprite-intro.gif) | Build a pose | Copy a pose | Animate two poses |
| [Entities](../guides/workspace-help/README.md#entities) | [Entity basics](../guides/workspace-help/entity-intro.gif) | Define a player | Adjust a hitbox | Create a pickup |
| [Maps](../guides/workspace-help/README.md#maps) | [Map basics](../guides/workspace-help/map-intro.gif) | Create a room | Stamp a group | Place an entity |
| [Sounds](../guides/workspace-help/README.md#sounds) | [Sound basics](../guides/workspace-help/sound-intro.gif) | Preview an effect | Edit a tone | Import a sound |
| [Emulator](../guides/workspace-help/README.md#emulator) | [Emulator basics](../guides/workspace-help/emulator-intro.gif) | Build and play | Use the controls | Pause and restart |
| [Logs](../guides/workspace-help/README.md#logs) | [Log basics](../guides/workspace-help/log-intro.gif) | Find a build error | Filter messages | Copy log entries |

### Palette basics

The [project template](../../internal/smsengine/gui/editor/project/project.go) assigns Fern and Ember to separate slots before the blank sheet captures its artwork colors. Existing manifests retain their assignments. The two 16-byte build assets are `Palette` and `SpriteColors`. The [creation checks](../../internal/smsengine/gui/editor/project/project_test.go) cover fresh projects and reopening shared slots.

The three step links introduce inks, compare the two starting palettes and explain runtime swaps. The [compact comparison](../images/frontend/palette-basics-848.png) and the wide view show the same [indexed drawing](../guides/workspace-help/palette.go) in both palettes. The editor test checks all 3,072 pairs of pixels against the two slots and verifies the new project still contains one blank tile. The Night palette appears only in the tutorial.

In a disposable new project on Ubuntu x64 at `679d4c5f` with these local edits, Build & Play matched two headless `smsengine-cli rom build` runs. The 32 KiB kit ROM had checksum `d07b` and SHA-256 `5d4a67495cce185cf27591e113445a3512186df2460f0b0b232d49e05b1e5d54`. The unchanged sample program fills the screen green. [ROM validation](../../.agents/skills/validate-rom/SKILL.md) with Genesis Plus GX v1.7.4 20221128, Master System II, NTSC-U, BIOS and overscan disabled, gave solid green 256 × 192 frames after 100 frames and 100 more after reset. The audio capture was silent. This checks the starter build and startup behavior. The dinosaur comparison runs in Help.

### Links to individual steps

The [Palettes guide at 1160 × 820](../images/frontend/workspace-help-1160.png) and [Maps guide at 848 × 620](../images/frontend/workspace-help-848.png) use the same icons as their tabs. Each task and playback action pairs an icon with its label. The numbered arrow and instruction share one link.

The [playback tests](../../internal/smsengine/gui/editor/workspace_help_test.go) opened all 96 step links and compared the first displayed image with the same frame in sequential playback. In the running editor, step 2 of Palette basics showed both dinosaurs. Step 2 of Create a palette opened on ink selection. Step 3 of Pause and restart opened on Restart. The number 3 key opened the rename step in Animate two poses.

### Standalone articles

Each of the [96 pages](../guides/workspace-help/README.md) introduces one subject, explains how it works and includes a captioned illustration. The [reader](../../internal/smsengine/gui/editor/help_article.go) displays the same Markdown text as the standalone guide. The [wide view](../images/frontend/workspace-article-1160.png) shows the complete introduction to palettes. The [compact view](../images/frontend/palette-basics-848.png) keeps the comparison and links in view as the reader scrolls.

The [article checks](../guides/article_test.go) verify the index, related links and embedded recordings. The editor checks cover all 96 article links, captions, matched GIF frames, scrolling, switching pages, replay, enlargement and recovery from missing media. In the running editor, both the F key and a click enlarged the dinosaur comparison. Returning with Escape restored the same paused image and text position. The Maps and Logs articles also opened from a fresh user profile.

### Palettes first

The [tab order test](../../internal/smsengine/gui/editor/editor_test.go) checks the visible names and click targets. Opening or replacing a project now activates Palettes. The [folder tests](../../internal/smsengine/gui/editor/file_browser_test.go) check that a double-click on Open cannot select a palette or change a swatch. First visits use the same tab IDs as before the reorder.

The [wide](../images/frontend/palettes-1160.png) and [compact](../images/frontend/palettes-848.png) references show the new starting view. The Tiles and Import comparisons changed in the navigation strip at both sizes. Palettes and Tiles exchanged places, Maps moved ahead of Sounds, and Maps, Sounds and Logs gained plural labels. Below the navigation strip, the comparisons matched within the existing blinking caret allowance. The excluded status bar also shows Help.

The Project palettes row now uses the same icon-only format as Tiles. The plus, pencil and trash can open the New, Rename and Delete forms. Checked hover labels and cancellation in the running editor at both sizes. The [button tests](../../internal/smsengine/gui/editor/palettes_test.go) click both edges of each icon and check that cancelling leaves the catalog and history unchanged.

### Local verification

- The [Linux packaging check](../../internal/release/package.py) built and extracted the local checkout in a temporary directory. It matched 215 library files and reproduced the Red Suns and Tidewatch reference builds. This used the existing packaging version metadata. The archive was a local test build.
- Before the tab reorder, launched the extracted executable in a fresh profile outside the checkout. Opened the steps and player for every task, with Tiles through Entities at 1160 × 820 and Sound through Log at 848 × 620. Checked the captions and task titles, the eight visit markers and the unchanged project file. Restarted with a different copy and used F1, Pause, Replay and Back to steps.
- The [Tiles and Import probe](../../.agents/skills/verify-frontend/scripts/workspace.py) matched the approved views at both sizes within the existing caret allowance. The [Emulator toolbar probe](../../.agents/skills/verify-toolbar-visual/scripts/check.py) passed both baseline sizes with `--hover-only`.
- UI generation and check mode, dependency audit, headless CLI and interaction tests, SMS Engine and frontend package tests, focused vet, both command builds and a Windows x64 cross-build passed. The display-free CLI built Pickup Room with both display variables unset.

The new and changed local documentation links resolved. Each title and recording in the standalone guide matched the in-app task and its embedded file.

The desktop checks used Ubuntu x64, Xvfb, `EGL_PLATFORM=x11`, software rendering and disposable profiles. Native Windows and macOS interaction, physical audio and independent reader testing remain unverified.

## Public video series

The [YouTube playlist](https://www.youtube.com/playlist?list=PLKouJZgrvwW4) contains the nine episodes in order. YouTube reported public visibility for the playlist and all nine processed videos. Anonymous requests to YouTube’s preview endpoint returned the expected titles. This checks public access to the metadata. It does not test streaming on every device.

The release uses fixed YouTube destinations in [Help → Episodes](../images/frontend/help-episodes-848.png). Each workspace selects its own video. **Watch on YouTube**, **Y** and **Space** open the selected episode in playlist context. **Playlist** and **P** open the whole series. The editor uses no local videos, upload receipts or sign-in credentials. Written tutorials and GIFs remain available offline.

In a clean Linux Xvfb profile with no Videos folder, a test desktop handler captured 13 launches at each of 1160 × 820 and 848 × 620. The nine row links, two playback keys and two playlist actions matched the published destinations. Reopening Help returned to Palettes without modifying the manifest. The course archive and guide contain the same nine watch links. Neither the release nor the archive needs video files.

The [Videos page](https://omg.xyz.br/videos.html) uses the episode guide for titles, running times, playlist order and YouTube destinations. The site preview passed the local link and sitemap checks for all 60 pages. The release verifier checks the editable course ZIP against a reviewed digest. All 17 project folders were checked with the CLI. Sixteen built successfully, including a byte-for-byte match for the final cartridge. The Logs starter produced the intended missing `comet.go` error. The ZIP contains no ROMs or videos.

The production notes below document the earlier private review builds. Their local playback controls were removed for release.

## Video pilot review

The [episode guide](../guides/workspace-help/the-last-hatchling.md) starts with Palettes and follows the same project through the other seven tabs and the final Go lesson. The [video section](../images/frontend/workspace-help-1160.png) keeps the steps and skip action visible. The [compact list](../images/frontend/help-episodes-848.png) opens on the current tab and shows the playback options available for each episode. Pip’s small portrait ships with the editor. The recordings and private review IDs stay outside Git.

The 146-second pilot uses a disposable empty project. After recording, the saved manifest contained Fern in slot 0 and Hatchling in slot 1. Comparing the two color arrays confirmed that only ink 9 changed between Ember and Hatchling. The dinosaur beside the editor illustrates that change. The project is ready for drawing the tiles in the next lesson.

In Linux Xvfb, all eight tabs opened their episode lists. At 1160 × 820 and 848 × 620 a test desktop handler recorded the correct video path and private watch URL from mouse and keyboard input. Tests also cover missing media, invalid receipts, launch errors and returning to the same task. FFmpeg decoded the full master and recovered the English captions byte for byte. GStreamer reached the end with test outputs. These checks cover file playback and desktop launch targets. Viewing the private stream requires access to the channel.

## Tiles episode review

[The first meal](../guides/workspace-help/the-last-hatchling.md#episode-2--the-first-meal) continues from the pilot’s saved project. Its palettes stayed unchanged. The new Nest sheet contains a 2 × 2 Shell group and two single tiles named Berry and Leaves. All 384 pixels in the saved groups matched the ink charts.

At both window sizes, a test desktop handler recorded the correct targets for both episodes with the mouse and keyboard. FFmpeg decoded the 190-second recording and recovered the English captions byte for byte. GStreamer played the MP4 through to the end with test outputs.

## Sprites episode review

[Out of the shell](../guides/workspace-help/the-last-hatchling.md#episode-3--out-of-the-shell) adds the [Cast sheet](../guides/workspace-help/cast-poses.png) to a copy of the Tiles project. Reconstructing all nine poses from their saved part offsets and hardware patterns reproduced all 6,080 source pixels, including transparent corners. Run uses four five-tick frames. Hatch plays once. Swim and Chase repeat. The palette catalog and Nest sheet remained unchanged.

In Linux Xvfb, the [episode list](../images/frontend/help-episodes-848.png) opened on Sprites. With test receipts, mouse and keyboard selections resolved to the expected targets at both window sizes. Both extracted project folders also opened without changes. A test desktop handler confirmed the local file and private URL with the upload receipt. FFmpeg decoded the full 296-second recording and recovered the English captions byte for byte. Signed-in playback on YouTube remains unverified.

## Entities episode review

[A hungry pursuer](../guides/workspace-help/the-last-hatchling.md#episode-4--a-hungry-pursuer) adds Fruit, Goggles and Rock to the Sprites project. All 448 pixels in the Supplies charts matched the saved tile data and palette slots. The original palettes, nine poses and four animations stayed intact. Reconstructing eight frames from the saved sprite parts confirmed the artwork for the [four definitions](../guides/workspace-help/entity-boxes.png).

The [contact example](../guides/workspace-help/berry-contact.gif) moves the berry across the tail, up to the body's left edge and one pixel farther. Intersection areas were 0, 0 and 8 square pixels. The planned Go rule awards points only on the last frame. Pursuer uses a zero-point pickup as a spawn marker. The lesson ends before map placement or game logic.

At 1160 × 820 and 848 × 620 in Linux Xvfb, Help opened the episode list on Entities. Using both test receipts and the private upload receipts, a test desktop handler captured the expected file paths and YouTube URLs for Entities and Sprites by mouse and keyboard. The starter and finished projects opened from the extracted archive without changes. Both offered the local video and the private YouTube link.

FFmpeg decoded all 284 seconds and recovered all 101 English captions byte for byte. GStreamer played the recording through to the end with test outputs. YouTube confirmed a private upload. Signed-in playback on YouTube remains unverified.

## Maps episode review

[From caves to the coast](../guides/workspace-help/the-last-hatchling.md#episode-5--from-caves-to-the-coast) continues from the Entities project. The CLI previews reproduced all seven 256 × 192 source sheets in Fern. The [room plan](../guides/workspace-help/maps-route.png) records every anchor. The saved project has seven starts, thirteen berries, two pursuer markers and one mask. The solid row in each room spans columns 0 to 31. Only Nest and Desert add the four solid cells of a rock. The mask appears in Beach at (20, 19) before the underwater room. The [jump illustration](../guides/workspace-help/desert-jump.gif) shows how the three Desert berries hint at the path over the rock.

The editor exported 380 of 448 background patterns. Two builds of the finished project produced the same 32 KiB kit image with SHA-256 `838bd43c0bdd3acaa672b4251957419f48d194524c64666d23608858e7faaa11`. The project keeps the original Go starter. A separate temporary display program loaded the exported artwork and advanced one room on each press of Button 1. Two builds of this test image produced SHA-256 `5b3b023e6b62909ec868e5cfeb5f0a959c42655d8d132f92fef22fcd68e24909`. Both images passed the kit header and checksum check. The binaries stay outside Git.

The SMS Engine standalone player on Linux Xvfb displayed the seven test screens and looped to Nest. Genesis Plus GX v1.7.4 in NTSC mode displayed the same screens at frames 140 through 380 in steps of 40. The capture at 520 after reset matched the initial room. With the player captures sampled at native resolution and the Genesis Plus GX color channels rounded to SMS levels, all 344,064 pixels matched the saved Base and Scenery layers in each emulator. These checks cover map rendering. Movement, enemy logic, swimming and room transitions still need game code.

At 1160 × 820 and 848 × 620, Help opened the episode list on Maps. With both test receipts and private upload receipts, a test desktop handler captured the expected local files and YouTube URLs for Maps and Entities using the mouse and keyboard. The starter and finished projects opened from the extracted archive without changes. Both offered the local Maps recording and its private YouTube link.

FFmpeg decoded all 340 seconds and recovered all 115 English captions byte for byte. GStreamer played the recording through to the end with test outputs. YouTube confirmed a private upload. Signed-in playback on YouTube remains unverified.

## Sounds episode review

[Into the volcano](../guides/workspace-help/the-last-hatchling.md#episode-6--into-the-volcano) starts with the saved Maps project. In the Sounds editor, renaming Effect 1 to FireCall preserved its export as `Effect`. Adding Liftoff created a second editable effect. Only `sound` and `effects` changed in the manifest. A second pass through the editor reproduced the saved data byte for byte. The eight rows in the guide match the settings of the two effects. The [animated comparison](../guides/workspace-help/sound-steps.gif) slows down the steps so the final six frames of noise are visible.

The video uses SMS Engine’s PSG preview for all 16 demonstrations, including the starting beep, partial effects and solo tracks. At 44,100 Hz, FireCall produced 22,078 stereo frames and Liftoff produced 44,156. The project keeps the plain Go starter. Playing Liftoff from Go requires a second export binding. Neither the jump nor the takeoff illustration is a gameplay capture.

At revision `679d4c5f` with local workspace changes, two CLI builds of the finished project produced the same 32 KiB image with SHA-256 `d783c471a3cdca10250e8583641660de441d33f0994fb213adaf5a5bab4356c6`. A temporary copy added a PSG asset for Liftoff and a test program that played FireCall in Volcano and Liftoff in Rocket. Two builds produced SHA-256 `e5ee0c1bc1e252e63951868ff69dfb4978d1189016646b3af4164ee8813d6e5a`. Both images passed the kit header and checksum checks. The test image’s two exported files matched the preview encoder’s 25 and 29 bytes. The test program and binaries remain outside Git.

In SMS Engine and Genesis Plus GX v1.7.4, frames 100 and 360 showed Volcano and frame 235 showed Rocket. All three frames matched the map pixels after rounding the independent captures to SMS color levels. The Genesis Plus GX replay used NTSC, `wait:370 reset:130` and captures at 100, 235, 360 and 470. Frame 470 matched frame 100 after reset. Both emulators produced a half-second call and a one-second launch. The call rose from about 295 Hz to 447 Hz, then fell to 211 Hz. An isolated PipeWire monitor also captured both sounds from the standalone player on Linux Xvfb. These are software checks.

FFmpeg decoded all 5,960 frames of the 298-second recording, and the 121 embedded English captions matched the source file byte for byte. The final mix measured −16.8 LUFS integrated and −1.8 dBFS true peak. GStreamer reached the end with test outputs. YouTube confirmed a private upload. A test desktop handler verified the local files and private URLs for Sounds and Maps with mouse and keyboard at 1160 × 820 and 848 × 620. Both projects in the extracted archive reopened without changes and offered both playback options. Signed-in YouTube playback remains unverified.

## Emulator episode review

[Escape from Earth](../guides/workspace-help/the-last-hatchling.md#episode-7--escape-from-earth) starts from an Episode 7 copy of the Sounds project with a playable Go checkpoint, flight graphics and a second sound binding. The program starts in Volcano. It can collect berries, jump the charging dinosaur, walk to the rocket, launch and dodge three waves. The previous rooms are still in the project. A complete game, the comet fight and the reunion remain later lessons.

In Maps, moving the second berry kept the original placement ID and changed just the row from 18 to 12. The [comparison](../guides/workspace-help/volcano-jump.gif) uses the same inputs in both builds. The SMS Engine recording shows one berry collected in Start and two in Finished. The two exported PSG effects match the Sounds project byte for byte. On Linux Xvfb the desktop editor reached **Orbit Clear** and **Z** started another run.

At revision `679d4c5f` with local changes, two CLI builds of each project matched each other and the cartridge from **Build & Play**. The 64 KiB banked images passed the kit header and checksum checks. The project pack contains the two manifests, their Go sources, instructions and an illustrated comparison. Both ROMs and the pack stay outside Git.

| Project | SHA-256 | Kit checksum |
| --- | --- | --- |
| Start | `e76522bddca79cb401fb296ec66c0e3a347d607e8b1ac4a32584341208c3784b` | `f6ed` |
| Finished | `f025912af9227b063103df59fb02d715de24ec94fc4cc4ad3848fb488e2f62fd` | `f72c` |

Replay inputs use controller 1, with durations in frames and `1` for button 1. Both SMS Engine and Genesis Plus GX v1.7.4 in NTSC mode cleared the three waves, showed **Caught** on a missed jump and allowed a flight retry after **Impact**.

- Both builds used `wait:130 right:68 1:8 right:410 wait:10 1:10 wait:158 left:10 wait:159 right:10 wait:170 right:10 wait:201`. Genesis Plus GX added `reset:120`. Captures were at 100, 154, 220, 252, 280, 313, 420, 530, 580, 657, 768, 850, 972, 1080, 1185, 1270, 1310, 1340 and 1474.
- Start used `wait:110 right:191 wait:25 1:6 wait:88` for the missed jump and retry. Captures were at 100, 203, 276, 317 and 402.
- Finished used `wait:130 right:68 1:8 right:410 wait:10 1:10 wait:360 1:8 wait:200` for the impact and retry. Captures were at 520, 786, 970, 1070 and 1190.

After rounding Genesis Plus GX colors to SMS levels, 44 of 48 captures matched SMS Engine frame N + 1, counting from one and using frame 121 for the reset comparison. At frames 280 and 1474 in each run, the pursuer’s bob was one pixel higher in Genesis Plus GX. The collision check uses a fixed height. The other pixels matched. These tests cover software emulation only.

With both test receipts and confirmed private upload receipts, Help opened on Emulator and routed the local files and private URLs for Emulator and Sounds to a test desktop handler at 1160 × 820 and 848 × 620 using both the mouse and keyboard. Both projects opened from the extracted archive without changes. Each offered the local recording and the private link and built the expected Volcano screen.

FFmpeg decoded all 5,160 frames of the 258-second video and recovered 91 English captions byte for byte. The mix measured −16.6 LUFS integrated and −1.7 dBFS true peak. GStreamer reached the end using test outputs. The final recording contains three FireCall examples and the Liftoff effect. YouTube confirmed a private upload. Signed-in playback remains unverified.

## Logs episode review

[The comet test](../guides/workspace-help/the-last-hatchling.md#episode-8--the-comet-test) adds the comet fight to a project copy with the previous volcano and flight checkpoint. **Start** and **Finished** contain the same manifest and four identical Go source files. In Start, the name `cmd/comets.go` differs from the declared `cmd/comet.go`. The [animated guide](../guides/workspace-help/comet-build.gif) shows why the old failure remains after a successful build when the filter displays only errors.

The CLI and the Linux Xvfb editor reproduced the missing-file error. Renaming the file in an extracted starter produced **ROM generated** in the same log. The editor showed both the earlier failure and the new success after restoring All levels. At 1160 × 820 and 848 × 620, a test handler recorded local files and YouTube destinations for Logs and Emulator using mouse clicks and keyboard shortcuts with test receipts.

At revision `679d4c5f` with local changes, both CLI builds and the corrected desktop **Build & Play** produced a 65,536-byte image with SHA-256 `f4022efa10d0841a2c557f7a91316d906b8ebffae44a21e5a09bbacc27789e79`. The banked header and checksum passed with `cfbd`. The comet and shots use 32 previously blank slots. The original unreferenced blank cells move to the compacted sheet area. The tile export stays at 444 patterns. Pulse and Burst add two sound effects.

SMS Engine and Genesis Plus GX v1.7.4 in NTSC mode produced the same 38 sampled screens after rounding the independent color channels to SMS levels and comparing frame N with SMS Engine frame N + 1. For the reset comparison, the reference was frame 151. In these routes `1` is Z and `2` is X. The numbers are held frames. Only the first independent replay adds a reset.

- **Miss, realign and win** used `wait:235 1:8 wait:52 left:9 wait:55 2:106 wait:45 right:10 wait:49 2:335 wait:85 reset:150`. Captures were at 130, 242, 350, 385, 471, 568, 606, 670, 706, 772, 810, 890 and 1139.
- **Impact and retry** used `wait:235 1:8 wait:900 1:9 wait:260`. Captures were at 170, 430, 858, 976, 1043 and 1285.
- **Direct hit and replay** used `wait:235 1:8 wait:54 2:350 wait:90 1:9 wait:260`. Captures were at 169, 320, 396, 459, 555, 660 and 870.
- **Volcano through comet** used `wait:130 2:8 wait:118 right:68 1:8 right:410 wait:10 1:10 wait:158 left:10 wait:159 right:10 wait:170 right:10 wait:201 wait:145 1:10 wait:60 2:362 wait:90`. Captures were at 90, 219, 346, 438, 690, 935, 1130, 1340, 1540, 1748, 1916 and 2118.

The first run produced three missed volleys and five hits. The impact test showed **IMPACT** and returned to the test menu. The longer route collected both berries, reached the pad, cleared all three waves and reached **COMET CLEAR**. Sound onsets on the four runs agreed within 13 milliseconds at an amplitude threshold of 0.003. These results cover software emulation only.

The extracted starter after the rename and the finished project both built the expected cartridge in SMS Engine. The desktop player reached **COMET CLEAR** from the finished copy. FFmpeg decoded all 5,100 frames of the 255-second video, and the 89 embedded English captions matched the source file byte for byte. The audio mix measured −16.5 LUFS integrated and −1.7 dBFS true peak. GStreamer played the export to the end with test outputs. YouTube confirmed the Logs upload as private.

## Go episode review

[A family reunion](../guides/workspace-help/the-last-hatchling.md#episode-9--a-family-reunion) closes the series. The [396-frame walkthrough](../guides/workspace-help/family-reunion.gif) shows how a single edit to the game loop changes the result of a capture. Both project copies include the same manifest and seven Go files. Only `cmd/main.go` differs. The guide’s complete code block matches that file in **Finished**. The egg, shell and hearts bring the export to 448 patterns. Pickup and Crack add two effects.

On revision `679d4c5f` with local changes, two CLI builds and **Build & Play** on an extracted copy of **Finished** produced the same 65,536-byte cartridge. Its SHA-256 was `abc6f96f464b57f7783d120912f2ab0cc520c182be02519fe55a78464ee3d14a`. The banked header passed with checksum `1b20`. The extracted **Start** matched the starter CLI build. Both showed the nest and left their manifests unchanged. The starter returned to the egg after the meadow. Intermediate builds returned there after the cave and after the reef.

In SMS Engine, the full route reached **TOGETHER AGAIN** with the hatchling beside three siblings. Pressing Z returned to the nest. Separate runs blocked entry without the mask or food and prevented early exit from the reef. Captures restarted the cave and volcano, an asteroid hit restarted the flight and a comet impact restarted only the fight.

For independent checks, Genesis Plus GX v1.7.4 used NTSC, no BIOS and no overscan. Frame numbers count from one. Compare frame N to SMS Engine frame N + 1, except for reset frame 5201, which uses frame 141 of the opening. After rounding channels to SMS levels, 46 of 61 frames matched exactly. Differences in the other 15 were in sprite regions. Eight of those matched a nearby frame within four frames. The two emulators agreed on the outcomes and all 89 sound onsets were within 13 ms at an amplitude threshold of 0.003. These checks cover software emulation only.

These replay inputs use held frame counts. Button 1 is Z and button 2 is X.

- **Reunion, replay and reset** used `wait:170 1:8 wait:344 right:140 1:10 right:363 wait:60 right:110 1:8 right:580 wait:70 1:8 wait:60 right:88 up:40 right:55 down:40 right:75 wait:60 right:68 1:8 right:410 wait:100 1:10 wait:158 left:10 wait:159 right:10 wait:170 right:10 wait:201 wait:148 1:10 wait:60 2:362 wait:688 1:8 wait:182 reset:140`. Captures were at 100, 230, 346, 460, 638, 700, 777, 917, 985, 1228, 1298, 1450, 1688, 1899, 1988, 2072, 2150, 2315, 2415, 2692, 2934, 3140, 3455, 3650, 3955, 4111, 4321, 4434, 4740, 5030, 5201.
- **Missing mask and incomplete reef** used `wait:170 1:8 wait:344 right:140 1:10 right:363 wait:60 right:110 1:8 right:241 1:9 right:159 wait:119 left:96 right:116 wait:35 1:8 wait:53 right:250 wait:75`. Captures were at 1441, 1485, 1666, 1931, 2075, 2360.
- **Missing food** used `wait:170 1:8 wait:344 right:140 1:10 right:363 wait:60 right:110 1:8 right:155 1:9 right:249 wait:94 left:196 right:215 wait:45`. Captures were at 1430, 1674, 2036.
- **Cave retry** used `wait:170 1:8 wait:344 right:140 1:10 right:215 wait:231 1:9 wait:55 right:250 wait:90`. Captures were at 865, 938, 1086, 1185, 1380.
- **Comet retry** used `wait:170 1:8 wait:344 right:140 1:10 right:363 wait:60 right:110 1:8 right:580 wait:70 1:8 wait:60 right:88 up:40 right:55 down:40 right:75 wait:60 right:68 1:8 right:410 wait:100 1:10 wait:158 left:10 wait:159 right:10 wait:170 right:10 wait:201 wait:148 1:10 wait:870 1:10 wait:160 1:8 wait:60 2:265 wait:520`. Captures were at 3301, 4390, 4520, 4644, 4776, 5000, 5400, 5630.
- **Volcano and flight retries** used `wait:170 1:8 wait:344 right:140 1:10 right:363 wait:60 right:110 1:8 right:580 wait:70 1:8 wait:60 right:88 up:40 right:55 down:40 right:75 wait:60 right:218 wait:80 1:9 wait:58 right:68 1:8 right:410 wait:100 1:10 wait:458 1:9 wait:162 left:10 wait:159 right:10 wait:170 right:10 wait:201 wait:148`. Captures were at 2442, 2520, 2670, 2893, 3310, 3611, 3890, 4450.

The [episode list](../images/frontend/help-episodes-848.png) includes Go after Logs. A Linux Xvfb test handler recorded the correct local paths and private YouTube destinations for both rows with mouse and keyboard at 1160 × 820 and 848 × 620. Both projects in the archive also opened the Go recording through the local player action before the private receipt existed, then offered both actions after upload.

FFmpeg decoded 7,480 frames over 374 seconds and recovered the 81 English captions byte for byte. Integrated loudness measured −16.6 LUFS with a true peak of −1.8 dBFS. GStreamer reached the end with test outputs. All nine YouTube upload receipts showed private visibility and uploaded status. The desktop test checked the watch URLs without playing the private streams.

The separate offline archive contains nine lessons, 96 illustrated articles and 17 project copies. All 1,231 local links and media references resolved. A fresh build from the extracted **09-go → Finished** project matched the included cartridge byte for byte. The recordings, review receipts, cartridge and archive remain outside Git.
