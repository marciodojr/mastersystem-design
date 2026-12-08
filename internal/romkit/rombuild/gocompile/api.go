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
	Name string
	Kind string
	Data []byte
}

type linkedAsset struct {
	Asset
	label int
}

type operation struct {
	symbol *types.Func
	frame  *function
	emit   func()
	psg    bool
}

func (c *compiler) registerSMS() (*types.Package, []operation) {
	pkg := types.NewPackage(smsPath, "sms")
	named := make(map[string]types.Type)
	for _, name := range []string{"Tiles", "Palette", "Effect"} {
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
		c.order = append(c.order, frame)
		operations = append(operations, operation{symbol, frame, emit, psg})
	}
	add("FillScreen", c.fillScreen, 0, false, nil, u8)
	add("WaitVBlank", c.waitVBlank, 0, false, nil)
	add("UploadTile", c.uploadTile, 2, false, nil, u16, named["Tiles"], u16)
	add("UploadPalette", c.uploadPalette, 0, false, nil, named["Palette"])
	add("SetBackgroundTile", c.setBackgroundTile, 0, false, nil, u8, u8, u16)
	add("Button1Pressed", func() { c.buttonPressed(controllerPortA, 0x10) }, 0, false, boolean)
	add("Button2Pressed", func() { c.buttonPressed(controllerPortA, 0x20) }, 0, false, boolean)
	add("Player2Button1Pressed", func() { c.buttonPressed(controllerPortB, 0x04) }, 0, false, boolean)
	add("Player2Button2Pressed", func() { c.buttonPressed(controllerPortB, 0x08) }, 0, false, boolean)
	add("StartEffect", c.startEffect, 0, true, nil, named["Effect"])
	add("StepEffect", c.stepEffect, 0, true, nil)
	pkg.MarkComplete()
	return pkg, operations
}

func (c *compiler) assetDeclarations(assets []Asset) (*ast.File, []linkedAsset, error) {
	if len(assets) == 0 {
		return nil, nil, nil
	}
	var source strings.Builder
	fmt.Fprintf(&source, "package main\nimport _smsAssetTypes %q\n", smsPath)
	var linked []linkedAsset
	seen := make(map[string]bool)
	for index, asset := range assets {
		if !token.IsIdentifier(asset.Name) || asset.Name == "_" || asset.Name == "main" ||
			types.Universe.Lookup(asset.Name) != nil || seen[asset.Name] {
			return nil, nil, fmt.Errorf("invalid or duplicate Go asset name %q", asset.Name)
		}
		seen[asset.Name] = true
		var typename string
		switch asset.Kind {
		case "tiles":
			typename = "Tiles"
		case "palette":
			typename = "Palette"
		case "psg":
			typename = "Effect"
		default:
			return nil, nil, fmt.Errorf("unsupported asset type %q", asset.Kind)
		}
		fmt.Fprintf(&source, "const %s = _smsAssetTypes.%s(%d)\n", asset.Name, typename, index)
		linked = append(linked, linkedAsset{Asset: asset, label: c.label()})
	}
	file, err := parser.ParseFile(c.files, "manifest-assets.go", source.String(), parser.SkipObjectResolution)
	return file, linked, err
}

func (c *compiler) emitAsset(asset linkedAsset) {
	c.bind(asset.label)
	if asset.Kind == "tiles" {
		count := len(asset.Data) / 32
		c.emit(byte(count), byte(count>>8))
	}
	c.emit(asset.Data...)
}
