# 176 · Design a wave in Go

[Roadmap](../roadmaps/v1.27.0.md#176-design-a-wave-in-go) · [Dependency 175](175-bring-the-fleet-home.md) · [Lesson 7](../guides/tidewatch/07-opening.md) · [Recovery template](../../romkit/examples/tidewatch/checkpoints/07-opening.go.txt)

**Complete locally.** Build the Lesson 6 project, make a saved copy called Long Pier, and change two values in [opening.go](../../romkit/examples/tidewatch/starter/cmd/opening.go). A reader can work offline with a plain-text editor and SMS Engine. [Recover Tidewatch](../../romkit/examples/tidewatch/course.go) restores the Lesson 6 manifest and writes the final version of that one file. The template suffix keeps the separate file out of Go's package list when the `smsrom` tag is enabled. An older preview without `opening.go` needs a fresh project to follow the exercise.

## What changes on the pier

The [walk reader](../../romkit/examples/tidewatch/starter/cmd/walk.go) takes Patter from the saved Skitter at (1,14). [PIER 01](../../romkit/examples/tidewatch/starter/cmd/voyage.go) selects `openingGroup`, which names the four `runners` in the [scouting table](../../romkit/examples/tidewatch/starter/cmd/scout.go). The [entry check](../../romkit/examples/tidewatch/starter/cmd/game.go) uses `openingGap` only on stage 1. Later Skitters and the crab keep their normal spacing. The [shop](../../romkit/examples/tidewatch/starter/cmd/refit.go) uses the same price for the quote, purchase, affordability and refund, including the Pierce portion of Skewer.

Tap **X** from the empty pier. At the bend press **Z, Z, Left, Up, Z, Right, Z** to use a Bolt with Pierce. After the victory press **Z**. Each test here uses the same route.

| Case | Entry gap | Pierce | After purchase | Walkers at frame 558 | At frame 866 | Final coins |
|---|---:|---:|---:|---:|---|---:|
| Practice 06 | 20 px | 1 | 4 | 4 | Won | 8 |
| Gap only | 40 px | 1 | 4 | 3 | Defending | 8 |
| Price only | 20 px | 2 | 3 | 4 | Won | 7 |
| Long Pier and Practice 07 | 40 px | 2 | 3 | 3 | Defending | 7 |

All four finished with both hearts and returned to eleven coins on retry. [TestTidewatchOpening](../../internal/romkit/rombuild/tidewatch_opening_test.go) compares recovery with edits made in a copy, checks the compiler diagnostic, builds the original again and probes the preceding walker's distance on every spawn. Selling before launch returned the full eleven coins after purchasing either Pierce alone or both ranks.

## Desktop and recordings

On Linux with X11 EGL and Xvfb, used Welcome to create Tidewatch and recover Practice 06. **Save a project copy** left the original open. Opened Long Pier under Recent projects and its file in VS Code in Restricted Mode. Changed 20 to 40 and 1 to 2, saved and introduced an extra n. With the prior image paused, **Build & Play** failed. **Log** showed `opening.go:7:17: undefined: runnners`. The last working image stayed intact. Restoring `runners` and saving produced a successful build with the Lesson 7 hash.

Long Pier finished with seven coins. Returned via **Tidewatch → Practice**. The original still showed the Fleet sheet and Patter in Entities. Its manifest and Go files matched the unedited reference byte for byte. It displayed a one-coin Pierce and won with eight coins. Reopening Long Pier from Recent projects preserved both edits. Checked the seven recovery rows at 1160 × 820 and 848 × 620. Opened Practice 07 at the smaller size and verified its source, manifest and rebuilt image against the edited project. The standalone player reached the two-coin Pierce prompt and closed normally.

Reviewed all [seven loops](../guides/tidewatch/images/07-opening/). The side-by-side comparison uses SMS Engine replay frames at matched inputs. The other six show the desktop copy, both code edits, error, repair, shop and return to Practice. Checked labels, releases, selected numbers, the diagnostic and restored animation. The local preview checked 21 pages, passed five site tests and built both extracted project archives. Tidewatch matched the starter hash. Red Suns retained its previous image.

## Reproduction

Local changes on `b0fa34b8`. Built each project twice in separate disposable folders, verified each pair and ran the 64 KiB banked cartridge check. The manifest's `sources` now includes the new Go file. These builds supersede earlier hashes for this revision.

| Project | Kit checksum | SHA-256 of 65,536 bytes |
|---|---|---|
| Starter | 93c8 | `b74d23f8dc4dd7e1432b914594058430881a9ad27b269edf3b9d2cecf1d11272` |
| Lesson 1 | 93d8 | `9c195e1464791f1d7e7231c5b416feea301cbe508636bdbd37fe1832c4c2dc2f` |
| Lesson 2 | 93d8 | `31bcf52223ab5a678f905bf07be423d16e6aa3689ad82784c9d0ba1d18fcb736` |
| Lesson 3 | 7f84 | `eaeac5090fe05169f32ff652dbface4f7eda928d22847e04491e7634352f88ad` |
| Lesson 4 | 7f84 | `5f2766c9d76ae33c8fb258b5b4917b875481f0350345b5cb458006f7f2b28c1e` |
| Lesson 5 | 7c38 | `79d44a2a5b4f0e7f2dee05500be5b455df9c9ba56cbdcc9df175fb73520fc1c9` |
| Lesson 6 | 7c38 | `1926f1ae712ee292701fac12ced3a8688f44307226c31bdec6707ed0e145a043` |
| Gap only | 7c4c | `98d98aef988118cba48e8b85c6d920c42cbcd26db063da042ec8e665eaaa68d1` |
| Price only | 7c39 | `af03764a57ca4d0022d11fa51d5c3f0cb9dc93ba9fb71899c92937ad0d006c58` |
| Lesson 7 | 7c4d | `e61c2d0a5d67d54837de52cce3f5a18259824aaf9d47fc5c74f556392d83b6dd` |

For the two isolated changes, begin with the Lesson 6 manifest and change just one value. To repeat the two main builds and the edited route from the repository root, run the following.

```sh
work=$(mktemp -d)
src=romkit/examples/tidewatch
for lesson in 6 7; do
  for name in first game; do
    dir="$work/$lesson-$name"
    cp -R "$src/starter" "$dir"
    cp "$src/checkpoints/06-fleet.json" "$dir/smsengine.json"
    if [ "$lesson" = 7 ]; then
      cp "$src/checkpoints/07-opening.go.txt" "$dir/cmd/opening.go"
    fi
    go run ./cmd/smsengine-cli rom build -o "$dir.sms" "$dir/smsengine.json"
  done
  cmp "$work/$lesson-first.sms" "$work/$lesson-game.sms"
done
cp "$work/7-game.sms" "$work/game.sms"
python3 .agents/skills/validate-rom/scripts/check.py --banked --expect-kib 64 "$work/game.sms" --out "$work/PIER" \
  --route 'wait:100 2:8 wait:112 1:8 wait:16 1:8 wait:16 left:8 wait:16 up:8 wait:16 1:8 wait:16 right:8 wait:16 1:8 wait:830 1:8 wait:88' \
  --capture 100 101 220 221 268 269 316 317 340 341 364 365 454 455 486 487 510 511 558 559 592 593 634 635 700 701 772 773 866 867 945 946 1040 1041 1200 1201 1296 1297
SMS_REPLAY_DIR="$work" go test -count=1 -v ./internal/romkit/rombuild -run '^TestReplayGXRoute$'
```

Used [the earlier core and comparison settings](168-lantern-pier.md#replays), Genesis Plus GX v1.7.4 20221128, Master System II, NTSC-U, BIOS and overscan off. Compare each first frame of a pair in GX with the second in SMS Engine after rounding RGB565 to SMS levels. All **76 of 76** opening comparisons matched across the four cases.

Repeated the [Echo and Fuse inputs](175-bring-the-fleet-home.md#replays) through rescue, including the three deliberate boss losses, retries and restart on Echo. All **586 of 586** campaign samples matched between emulators across Lessons 6 and 7. Those builds use Chisel at the pier. Comparing their GX frames across the two projects, only the two in-progress samples of wave 1 on each route changed. All later waves agreed.

Repeated the [starter and earlier checkpoint routes](175-bring-the-fleet-home.md#earlier-projects-and-reset). **170 of 172** older samples matched at the same offset. The leak and loss resets still differed at 1010, as recorded in 175. No emulator changes were made.

## Budget and integration

The starter used 26,613 code bytes, 1,674 resident asset bytes, 25 directory bytes and 4,440 free fixed bytes. The Lesson 6 desktop build used 1,707 resident bytes with 4,407 free. Both reported bank gaps of 1,277 and 8,487 bytes. The starter used 3,286 static RAM bytes, a 128-byte stack budget and 424 patterns. The opening tests peaked at 40,088 T-states with 29 data writes and the last at 10,943. The default campaign peaked at 51,679 and the busiest refit at 58,062 out of 59,736. Like the campaign probe, the opening trace excludes the full map transfer with the display blanked.

```sh
go test -tags smsrom -count=1 ./romkit/examples/tidewatch/...
go test -count=1 -v ./internal/romkit/rombuild ./romkit/examples/tidewatch -run '^Test(Tidewatch|PierCheckpoint|MaintainedWorkspacesBuildFromCopy|ExampleAssetDeclarationsAreCurrent)'
go test -count=1 ./internal/uigen ./internal/romkit
go vet ./internal/romkit/rombuild ./romkit/examples/tidewatch/... ./internal/smsengine/gui/editor/...
go run ./internal/uigen -all -check
python3 .agents/skills/verify-frontend/scripts/deps.py
go build -o romkit/build/bin/ ./cmd/smsengine-cli ./cmd/smsengine
env EGL_PLATFORM=x11 xvfb-run -a -s '-screen 0 1280x960x24' go test -count=1 ./internal/smsengine/... ./cmd/smsengine ./cmd/smsengine-cli
romkit/build/site-env/bin/python docs/site/build.py
romkit/build/site-env/bin/python docs/site/check.py
romkit/build/site-env/bin/python -m unittest discover -s docs/site
```

The [final two-course check](../roadmaps/v1.27.0.md#177-verify-both-tutorials) remains open. These checks cover a Linux development build and the local preview. Packaged release testing, native Windows and macOS, physical console behavior and an independent reader remain unverified.
