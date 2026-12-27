package gocompile

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
)

// Asset is a validated asset snapshot from the project manifest.
type Asset struct {
	Name           string
	Kind           string
	Data           []byte
	TilemapPalette *[16]byte
}

type linkedAsset struct {
	Asset
	label        int
	directory    []byte
	trackAddress int
}

type operation struct {
	symbol    *types.Func
	frame     *function
	emit      func()
	psg       bool
	tracks    bool
	headerRAM int
}

func (c *compiler) registerSMS(banked bool) (*types.Package, []operation) {
	pkg := types.NewPackage(smsPath, "sms")
	named := make(map[string]types.Type)
	for _, name := range []string{"Tiles", "Palette", "Effect", "Tilemap", "Environment", "Entities", "Actors"} {
		object := types.NewTypeName(token.NoPos, pkg, name, nil)
		named[name] = types.NewNamed(object, types.Typ[types.Uint16], nil)
		pkg.Scope().Insert(object)
	}
	u8, u16, boolean := types.Typ[types.Uint8], types.Typ[types.Uint16], types.Typ[types.Bool]
	var operations []operation
	add := func(name string, emit func(), temps int, psg bool, result types.Type, params ...types.Type) {
		parameters := make([]*types.Var, len(params))
		for index, param := range params {
			parameters[index] = types.NewParam(token.NoPos, pkg, "", param)
			// Switched readers push AF to save the caller's bank.
			if banked && (param == named["Tiles"] || param == named["Tilemap"]) {
				temps += 2
			}
		}
		var results *types.Tuple
		if result != nil {
			results = types.NewTuple(types.NewParam(token.NoPos, pkg, "", result))
		}
		signature := types.NewSignatureType(nil, nil, nil, types.NewTuple(parameters...), results, false)
		symbol := types.NewFunc(token.NoPos, pkg, name, signature)
		pkg.Scope().Insert(symbol)
		frame := &function{label: c.label(), temps: temps}
		c.functions[symbol] = frame
		operations = append(operations, operation{symbol: symbol, frame: frame, emit: emit, psg: psg})
	}
	add("FillScreen", c.fillScreen, 0, false, nil, u8)
	add("WaitVBlank", c.waitVBlank, 0, false, nil)
	add("SetHorizontalScroll", c.setHorizontalScroll, 0, false, nil, u8, boolean, boolean)
	add("SetVerticalScroll", c.setVerticalScroll, 0, false, nil, u8)
	headerStart := len(operations)
	add("ResetHeader", c.resetHeader, 0, false, nil)
	add("SetHeaderTile", c.setHeaderTile, 0, false, nil, u8, u8, u16)
	add("PrepareHeader", c.prepareHeader, 0, false, boolean, named["Tiles"], u16, u16)
	add("PanHeader", c.panHeader, 0, false, nil, u8)
	for i := headerStart; i < len(operations); i++ {
		operations[i].headerRAM = hudBytes
	}
	add("AddHeaderTiles", c.addHeaderTiles, 0, false, nil, u8, u8)
	operations[len(operations)-1].headerRAM = hudFineBytes
	add("RestoreHeaderTiles", c.restoreHeaderTiles, 0, false, nil, named["Tiles"], boolean)
	operations[len(operations)-1].headerRAM = hudFineBytes
	add("ScrollHeader", c.scrollHeader, headerBytes, false, nil, u8, u8)
	add("SetNameTile", func() { c.setBackgroundTile(28) }, 0, false, nil, u8, u8, u16)
	add("UploadTile", c.uploadTile, 2, false, nil, u16, named["Tiles"], u16)
	add("UploadPalette", c.uploadPalette, 0, false, nil, named["Palette"])
	add("SetBackgroundColor", c.setBackgroundColor, 0, false, nil, u8, u8)
	add("SetBackgroundTile", func() { c.setBackgroundTile(24) }, 0, false, nil, u8, u8, u16)
	add("UpPressed", func() { c.buttonPressed(controllerPortA, 0x01) }, 0, false, boolean)
	add("DownPressed", func() { c.buttonPressed(controllerPortA, 0x02) }, 0, false, boolean)
	add("LeftPressed", func() { c.buttonPressed(controllerPortA, 0x04) }, 0, false, boolean)
	add("RightPressed", func() { c.buttonPressed(controllerPortA, 0x08) }, 0, false, boolean)
	add("Button1Pressed", func() { c.buttonPressed(controllerPortA, 0x10) }, 0, false, boolean)
	add("Button2Pressed", func() { c.buttonPressed(controllerPortA, 0x20) }, 0, false, boolean)
	add("Player2Button1Pressed", func() { c.buttonPressed(controllerPortB, 0x04) }, 0, false, boolean)
	add("Player2Button2Pressed", func() { c.buttonPressed(controllerPortB, 0x08) }, 0, false, boolean)
	add("StartEffect", c.startEffect, 0, true, nil, named["Effect"])
	add("StepEffect", c.stepEffect, 0, true, nil)
	add("StageTilemap", func() { c.uploadTilemap(true) }, 0, false, nil, named["Tilemap"])
	add("Restart", func() { c.word(jump, 0) }, 0, false, nil)
	add("ShowDisplay", func() { c.videoRegister(1, 0x40); c.emit(0xc9) }, 0, false, nil)
	add("UploadTilemap", func() { c.uploadTilemap(false) }, 0, false, nil, named["Tilemap"])
	add("TileCount", func() { c.assetWord(true) }, 0, false, u16, named["Tiles"])
	add("RestoreMapTile", c.restoreMapTile, 2, false, nil, u8, u8, named["Tilemap"])
	add("LowerMapTile", c.lowerMapTile, 2, false, nil, u8, u8, named["Tilemap"])
	add("UploadSpritePalette", c.uploadSpritePalette, 0, false, nil, named["Palette"])
	add("SetSprite", c.setSprite, 0, false, nil, u8, u8, u8, u8)
	add("SetSprite16", c.setSprite16, 0, false, nil, u8, u8, u8, u8)
	add("SetSpriteRowY", c.setSpriteRowY, 0, false, nil, u8, u8, u8)
	add("HideSprite", c.hideSprite, 0, false, nil, u8)
	add("SetSpriteCount", c.setSpriteCount, 0, false, nil, u8)
	add("EnvironmentFlags", c.environmentFlags, 0, false, u16, named["Environment"], u16)
	add("EntityCount", func() { c.assetWord(false) }, 0, false, u16, named["Entities"])
	add("EntityPosition", c.entityPosition, 0, false, u16, named["Entities"], u16)
	add("EntityType", c.entityType, 0, false, u8, named["Entities"], u16)
	add("EntityDefinition", c.entityDefinition, 0, false, u8, named["Entities"], u16)
	add("ActorByte", c.actorByte, 0, false, u8, named["Actors"], u16)
	track := func(name string, emit func(), params ...types.Type) {
		add(name, emit, 0, false, nil, params...)
		operations[len(operations)-1].tracks = true
	}
	track("StartMusic", func() { c.startTrack(music) }, named["Effect"])
	track("StartAmbience", func() { c.startTrack(ambience) }, named["Effect"])
	track("PlayCue", func() { c.startTrack(cue) }, named["Effect"])
	track("StopAmbience", c.stopAmbience)
	track("SetMusicAttenuation", func() { c.attenuate(music) }, u8)
	track("SetAmbienceAttenuation", func() { c.attenuate(ambience) }, u8)
	track("StepAudio", c.stepAudio)
	pkg.MarkComplete()
	return pkg, operations
}

// AssetDeclarations renders the typed manifest constants used for Go type checking.
func AssetDeclarations(assets []Asset) ([]byte, error) {
	var source strings.Builder
	source.WriteString("//go:build smsrom\n\n// Code generated by smsengine project declarations. DO NOT EDIT.\n\npackage main\n")
	if len(assets) != 0 {
		fmt.Fprintf(&source, "\nimport _smsAssetTypes %q\n", smsPath)
	}
	seen := make(map[string]bool)
	for index, asset := range assets {
		if !token.IsIdentifier(asset.Name) || asset.Name == "_" || asset.Name == "main" ||
			types.Universe.Lookup(asset.Name) != nil || seen[asset.Name] {
			return nil, fmt.Errorf("invalid or duplicate Go asset name %q", asset.Name)
		}
		seen[asset.Name] = true
		var typename string
		switch asset.Kind {
		case "tiles":
			typename = "Tiles"
		case "palette", "palette1":
			typename = "Palette"
		case "tilemap":
			typename = "Tilemap"
		case "environment":
			typename = "Environment"
		case "entities":
			typename = "Entities"
		case "actorlib":
			typename = "Actors"
		case "psg":
			typename = "Effect"
		default:
			return nil, fmt.Errorf("unsupported asset type %q", asset.Kind)
		}
		fmt.Fprintf(&source, "\nconst %s = _smsAssetTypes.%s(%d)\n", asset.Name, typename, index)
	}
	return []byte(source.String()), nil
}

func (c *compiler) assetDeclarations(assets []Asset) (*ast.File, []linkedAsset, error) {
	if len(assets) == 0 {
		return nil, nil, nil
	}
	source, err := AssetDeclarations(assets)
	if err != nil {
		return nil, nil, err
	}
	c.byteEnvironments = CanPackEnvironments(assets)
	var linked []linkedAsset
	for _, asset := range assets {
		linked = append(linked, linkedAsset{Asset: asset, label: c.label()})
	}
	file, err := parser.ParseFile(c.files, "manifest-assets.go", source, parser.SkipObjectResolution)
	return file, linked, err
}

// CanPackEnvironments reports whether the shared EnvironmentFlags reader
// can use byte indexing. One wide flag requires words in every room.
func CanPackEnvironments(assets []Asset) bool {
	for _, a := range assets {
		if a.Kind != "environment" {
			continue
		}
		for i := 1; i < len(a.Data); i += 2 {
			if a.Data[i] != 0 {
				return false
			}
		}
	}
	return true
}

func (c *emitter) emitAsset(asset linkedAsset, compact bool) {
	if asset.Kind == "environment" && compact {
		for i := 0; i < len(asset.Data); i += 2 {
			c.emit(asset.Data[i])
		}
		return
	}
	if asset.Kind == "tiles" {
		count := len(asset.Data) / 32
		c.emit(byte(count), byte(count>>8))
	}
	if asset.Kind == "actorlib" {
		size := len(asset.Data)
		c.emit(byte(size), byte(size>>8))
	}
	if asset.Kind == "tilemap" {
		if asset.TilemapPalette == nil {
			c.emit(0)
		} else {
			c.emit(1)
			c.emit(asset.TilemapPalette[:]...)
		}
	}
	c.emit(asset.Data...)
}
