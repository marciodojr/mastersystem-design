// Package sms declares hardware operations understood by the SMS ROM compiler.
package sms

// Tiles names an immutable tile export from the project manifest.
type Tiles uint16

// Palette names an immutable background palette export.
type Palette uint16

// Tilemap names an immutable single-screen background map.
type Tilemap uint16

// Environment names immutable environmental properties for a room.
type Environment uint16

// Entities names immutable entity placements for a room.
type Entities uint16

// Actors names the ROM-backed entity and sprite definition tables.
type Actors uint16

// ActorByte reads a byte from a compiled actor library.
func ActorByte(library Actors, offset uint16) uint8 { targetOnly(); return 0 }

// EntityDefinition returns the definition index of a placement. Zero means no actor definition.
func EntityDefinition(entities Entities, index uint16) uint8 { targetOnly(); return 0 }

// EnvironmentFlags reads the ROM-backed property bits for one row-major cell.
func EnvironmentFlags(environment Environment, index uint16) uint16 { targetOnly(); return 0 }

// EntityCount returns the number of placement records.
func EntityCount(entities Entities) uint16 { targetOnly(); return 0 }

// EntityPosition returns a placement's row-major cell index.
func EntityPosition(entities Entities, index uint16) uint16 { targetOnly(); return 0 }

// EntityType returns 1 for a player spawn or 2 for a pickup.
func EntityType(entities Entities, index uint16) uint8 { targetOnly(); return 0 }

// Effect names an immutable PSG effect export.
type Effect uint16

// FillScreen initializes Mode 4 with a solid six-bit CRAM color.
func FillScreen(color uint8) { targetOnly() }

// WaitVBlank waits for and acknowledges the next vertical blank.
func WaitVBlank() { targetOnly() }

// SetHorizontalScroll shifts the Mode 4 background right by pixels, wrapping at
// 256. Optionally fix the top 16 lines and cover the left 8 pixels with the
// backdrop. Call during VBlank after FillScreen. Sprites use screen coordinates.
func SetHorizontalScroll(pixels uint8, lockTop, maskLeft bool) { targetOnly() }

// SetVerticalScroll sets the first background scanline shown at the top of
// the screen. The Mode 4 name table wraps after 224 lines.
func SetVerticalScroll(pixels uint8) { targetOnly() }

// ScrollHeader waits for VBlank and moves the top two rows to an adjacent
// name-table row (0..27, wrapping). It sets vertical scroll to the new row
// and extends the first row of scenery into any newly exposed space.
// Call in place of WaitVBlank.
func ScrollHeader(from, to uint8) { targetOnly() }

// ResetHeader sets vertical scroll to zero and invalidates the cached
// status rows. Call during VBlank before drawing a new map.
func ResetHeader() { targetOnly() }

// AddHeaderTiles reserves consecutive unused patterns for two-pixel pans.
// After each ResetHeader supply exactly 96 disjoint slots in 0..255.
func AddHeaderTiles(first, count uint8) { targetOnly() }

// RestoreHeaderTiles restores 48 of the last 96 reserved patterns from
// their original indices in tiles. With the screen blank, pass false then
// true on successive frames before adding new ranges.
func RestoreHeaderTiles(tiles Tiles, second bool) { targetOnly() }

// SetHeaderTile updates a cell in either status row. Use the unscrolled
// row (0 or 1) even during a pan. PrepareHeader refreshes shifted copies.
func SetHeaderTile(row, column uint8, pattern uint16) { targetOnly() }

// PrepareHeader captures the first three rows of a new map, then builds
// one shifted column per call, or two in compact mode. Reserve ranges of
// 36 and 156 unused VRAM patterns starting at first and rest. Use the same
// tile asset and ranges until ResetHeader. Start panning after this first
// returns true. Continue preparing changed columns before PanHeader.
func PrepareHeader(tiles Tiles, first, rest uint16) bool { targetOnly(); return false }

// PanHeader waits for VBlank and moves the playfield down by an absolute
// offset of 0..24 pixels, keeping the top two rows fixed. Step through
// offsets 0, 3, 5, 8 in compact mode or 0, 2, 4, 6, 8 with AddHeaderTiles.
// Repeat for each tile and reverse on descent.
func PanHeader(pixels uint8) { targetOnly() }

// SetNameTile writes a pattern anywhere in the 28 × 32 Mode 4 name table,
// including the four rows outside an unscrolled screen.
func SetNameTile(row, column uint8, pattern uint16) { targetOnly() }

// UploadTile copies a pattern from tiles into a Mode 4 pattern slot.
func UploadTile(destination uint16, tiles Tiles, index uint16) { targetOnly() }

// TileCount returns the number of patterns in the supplied export.
func TileCount(tiles Tiles) uint16 { targetOnly(); return 0 }

// UploadPalette copies the 16 background colors into CRAM.
func UploadPalette(palette Palette) { targetOnly() }

// UploadTilemap replaces the visible background after Mode 4 initialization.
// Workspace maps using Palette 1 also load the shared sprite color bank.
func UploadTilemap(tilemap Tilemap) { targetOnly() }

// StageTilemap blanks the display and loads a map. Start at VBlank and
// call ShowDisplay during the next VBlank after updating sprites.
func StageTilemap(tilemap Tilemap) { targetOnly() }

// ShowDisplay enables the Mode 4 display after StageTilemap.
func ShowDisplay() { targetOnly() }

// RestoreMapTile restores the complete background entry at a visible coordinate.
func RestoreMapTile(row, column uint8, tilemap Tilemap) { targetOnly() }

// LowerMapTile draws a saved background entry with its priority bit cleared.
func LowerMapTile(row, column uint8, tilemap Tilemap) { targetOnly() }

// UploadSpritePalette writes the shared sprite and alternate background colors.
func UploadSpritePalette(palette Palette) { targetOnly() }

// SetSprite writes one 8×8 sprite at a pixel coordinate. Slots range from 0 to 63.
func SetSprite(slot, x, y, pattern uint8) { targetOnly() }

// SetSprite16 draws a 16×16 pose in four consecutive sprite slots.
// Patterns start at pattern in row-major order. The first slot must be
// 0–60, x 0–247, y 0–183 and pattern 0–252.
func SetSprite16(first, x, y, pattern uint8) { targetOnly() }

// SetSpriteRowY moves count consecutive sprites to the same screen Y.
// The range must be nonempty and lie within slots 0..63.
func SetSpriteRowY(first, count, y uint8) { targetOnly() }

// HideSprite moves the sprite offscreen without ending the list.
func HideSprite(slot uint8) { targetOnly() }

// SetSpriteCount ends the active list after count sprites, from 0 through 64.
func SetSpriteCount(count uint8) { targetOnly() }

// SetBackgroundColor writes a six-bit SMS color to a background palette index (0–15).
func SetBackgroundColor(index, color uint8) { targetOnly() }

// SetBackgroundTile writes the pattern number at a visible tile coordinate.
func SetBackgroundTile(row, column uint8, pattern uint16) { targetOnly() }

// UpPressed reports the current state of Player 1 Up.
func UpPressed() bool { targetOnly(); return false }

// DownPressed reports the current state of Player 1 Down.
func DownPressed() bool { targetOnly(); return false }

// LeftPressed reports the current state of Player 1 Left.
func LeftPressed() bool { targetOnly(); return false }

// RightPressed reports the current state of Player 1 Right.
func RightPressed() bool { targetOnly(); return false }

// Button1Pressed reports the current state of Player 1 Button 1.
func Button1Pressed() bool { targetOnly(); return false }

// Button2Pressed reports the current state of Player 1 Button 2.
func Button2Pressed() bool { targetOnly(); return false }

// Player2Button1Pressed reports the current state of Player 2 Button 1.
func Player2Button1Pressed() bool { targetOnly(); return false }

// Player2Button2Pressed reports the current state of Player 2 Button 2.
func Player2Button2Pressed() bool { targetOnly(); return false }

// StartEffect mutes and initializes PSG playback for the supplied effect.
func StartEffect(effect Effect) { targetOnly() }

// StepEffect advances playback by one video frame. Call it once per VBlank.
func StepEffect() { targetOnly() }

// StartMusic loops a track from its first step at authored volume.
func StartMusic(effect Effect) { targetOnly() }

// StartAmbience loops a track over music on the channels it updates.
func StartAmbience(effect Effect) { targetOnly() }

// StopAmbience releases the ambience channels on the next StepAudio.
func StopAmbience() { targetOnly() }

// PlayCue replaces the current one-shot cue, overriding ambience and music.
func PlayCue(effect Effect) { targetOnly() }

// SetMusicAttenuation adds 0–15 attenuation steps to the music.
func SetMusicAttenuation(amount uint8) { targetOnly() }

// SetAmbienceAttenuation adds 0–15 attenuation steps to ambience.
func SetAmbienceAttenuation(amount uint8) { targetOnly() }

// StepAudio advances all three tracks once per VBlank. Use this family
// separately from StartEffect and StepEffect.
func StepAudio() { targetOnly() }

// Restart jumps to cartridge startup, reinitializing the stack and globals.
// It does not reset hardware registers or VRAM and never returns.
func Restart() { targetOnly() }

func targetOnly() {
	panic("sms hardware operations can only run in an SMS ROM built by smsengine")
}
