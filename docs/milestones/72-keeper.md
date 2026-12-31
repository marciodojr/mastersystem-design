# Milestone 72 — Receive the erased grimoire

Complete after [village audio](71-village-audio.md). [Play the ceremony](../../romkit/examples/grimoires/README.md#meet-the-keeper) · [Roadmap](../roadmaps/v1.12.0.md#72-receive-the-erased-grimoire)

The keeper occupies two background tiles in the hall doorway. The existing solid wall lets the traveler face north without stepping through the keeper. The [game](../../romkit/examples/grimoires/cmd/main.go) accepts Button 1 at column 16, row 10 between steps. It samples the button during movement and dialogue so holding it cannot trigger another action.

The first press opens the offer. The second sets the session flag and reveals that the pages are blank. The third restores the map. Subsequent conversations show the hint about the western page. The flag lives in SMS work RAM for the session and clears on restart.

Three lines use 28 glyph indices each. Patterns 97–123 encode a space and A–Z. The game draws or restores two cells per frame on row 21, columns 2–29. Movement pauses while the score, fountain, cape and page continue.

## Evidence

Run from the repository root with Go 1.27.4 on linux/amd64.

```sh
go test -count=1 -v ./romkit/examples/grimoires ./romkit/examples -run '^Test(GrimoiresBanked|ExampleTileSetsMatchBundledLibrary)$'
```

- Two builds matched. Code used 7,844 bytes, assets 8,222 and the header 16, leaving 16,686 bytes in the 32 KiB ROM.
- The [machine replay](../../romkit/examples/grimoires/game_test.go) checked distant and wrong-facing presses, a 50-frame hold, movement during dialogue and every glyph in all three panels. Full-screen comparisons after closing verified the map and player position. Walking away and returning produced only the hint.
- Genesis Plus GX (Ubuntu libretro 1.7.4+git20221128-2build1) ran 720 frames. From spawn, walk four cells north, one west, six north and two east. Face north and press Button 1 four times with releases. Captures at frames 310, 390, 455 and 550 showed the offer, blank book message, restored village and hint. The guide shows the first capture. Physical hardware remains untested.
