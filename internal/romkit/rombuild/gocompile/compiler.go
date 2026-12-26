// Package gocompile compiles the SMS Go subset to cartridge payloads.
package gocompile

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
)

const smsPath = "github.com/marciodojr/mastersystem-design/romkit/sms"

type smsImporter struct {
	pkg *types.Package
}

func (importer smsImporter) Import(path string) (*types.Package, error) {
	if path != smsPath {
		return nil, fmt.Errorf("unsupported import %q", path)
	}
	return importer.pkg, nil
}

type compiler struct {
	emitter
	files            *token.FileSet
	info             types.Info
	storage          map[*types.Var]storage
	functions        map[*types.Func]*function
	order            []*function
	trap             int
	assets           map[types.Object]*linkedAsset
	byteEnvironments bool
	bankShadow       int
	psgState         int
	static           int
	header           bool
	data             []initializer
}

type storage struct {
	address int
	local   bool
}

type initializer struct {
	address int
	value   int
}

type function struct {
	label int
	pos   token.Pos
	frame int
	temps int
	calls []functionCall
}

type functionCall struct {
	target *function
	depth  int
}

// Compile compiles the supplied Go files in manifest order.
func Compile(paths []string, assets ...Asset) ([]byte, error) {
	return compile(paths, assets, new(Usage), nil)
}

// CompileWithUsage compiles a payload and reports its emitted code and asset sizes.
func CompileWithUsage(paths []string, assets ...Asset) ([]byte, Usage, error) {
	var usage Usage
	payload, err := compile(paths, assets, &usage, nil)
	return payload, usage, err
}

func compile(paths []string, assets []Asset, usage *Usage, banks *bankLayout) ([]byte, error) {
	c := &compiler{
		files:     token.NewFileSet(),
		storage:   make(map[*types.Var]storage),
		functions: make(map[*types.Func]*function),
		static:    staticStart,
		info: types.Info{
			Defs:  make(map[*ast.Ident]types.Object),
			Uses:  make(map[*ast.Ident]types.Object),
			Types: make(map[ast.Expr]types.TypeAndValue),
		},
	}
	c.code = bytes.Repeat([]byte{0xff}, codeStart)
	c.trap = c.label()
	files, err := c.parse(paths)
	if err != nil {
		return nil, err
	}
	sms, operations := c.registerSMS(banks != nil)
	generated, linked, err := c.assetDeclarations(assets)
	if err != nil {
		return nil, err
	}
	checkFiles := files
	if generated != nil {
		checkFiles = append(append([]*ast.File(nil), files...), generated)
	}
	config := types.Config{
		GoVersion: "go1.24",
		Importer:  smsImporter{pkg: sms},
		Sizes:     &types.StdSizes{WordSize: 4, MaxAlign: 1},
	}
	pkg, err := config.Check("main", c.files, checkFiles, &c.info)
	if err != nil {
		return nil, err
	}
	main, ok := pkg.Scope().Lookup("main").(*types.Func)
	if !ok {
		return nil, c.errorf(files[0].Package, "project requires func main()")
	}

	for _, file := range files {
		for _, declaration := range file.Decls {
			if err := c.register(declaration); err != nil {
				return nil, err
			}
		}
	}
	c.assets = make(map[types.Object]*linkedAsset)
	for i := range linked {
		c.assets[pkg.Scope().Lookup(linked[i].Name)] = &linked[i]
	}
	used := make(map[types.Object]bool)
	for _, object := range c.info.Uses {
		used[object] = true
	}
	if banks != nil {
		if c.static >= staticLimit {
			return nil, fmt.Errorf("static RAM has no room for mapper shadow")
		}
		c.bankShadow = c.static
		c.static++
	}
	var singleEffect, tracks bool
	for _, op := range operations {
		if used[op.symbol] {
			c.header = c.header || op.header
			singleEffect = singleEffect || op.psg
			tracks = tracks || op.tracks
		}
	}
	if singleEffect && tracks {
		return nil, fmt.Errorf("cannot combine single-effect and track playback")
	}
	if singleEffect || tracks {
		size := 3
		if tracks {
			size = trackRAM
			for i := range linked {
				if linked[i].Kind == "psg" {
					data, err := trackRecords(linked[i].Data)
					if err != nil {
						return nil, fmt.Errorf("%s: %w", linked[i].Name, err)
					}
					linked[i].Data = data
				}
			}
		}
		if c.static+size > staticLimit {
			return nil, fmt.Errorf("static RAM has no room for PSG runtime state")
		}
		c.psgState = c.static
		c.static += size
	}
	entry := c.functions[main]
	if banks != nil {
		if banks.reserveTracks && tracks {
			if err := banks.placeTracks(linked); err != nil {
				return nil, err
			}
		}
		if err := banks.placeAssets(linked, c.byteEnvironments); err != nil {
			return nil, err
		}
		usage.BankFreeBytes = banks.free
	}
	c.startup(entry.label, banks)
	for _, file := range files {
		for _, declaration := range file.Decls {
			if decl, ok := declaration.(*ast.FuncDecl); ok {
				if err := c.compileFunction(decl); err != nil {
					return nil, err
				}
			}
		}
	}
	for _, operation := range operations {
		if operation.symbol.Name() == "FillScreen" || used[operation.symbol] {
			// Only linked operations contribute temporary storage to the stack budget.
			c.order = append(c.order, operation.frame)
			c.bind(operation.frame.label)
			operation.emit()
		}
	}
	usage.CodeBytes = len(c.code)
	c.linkAssets(linked, usage)
	usage.CapacityBytes = romLimit
	if usage.RemainingBytes() < 0 {
		if banks != nil {
			return nil, fmt.Errorf("fixed ROM exceeds capacity by %d bytes (%d code + %d resident assets + %d directory)", -usage.RemainingBytes(), usage.CodeBytes, usage.AssetBytes, usage.DirectoryBytes)
		}
		return nil, fmt.Errorf("ROM payload exceeds cartridge capacity by %d bytes (%d code + %d assets, %d bytes available before the header)",
			-usage.RemainingBytes(), usage.CodeBytes, usage.AssetBytes, usage.CapacityBytes)
	}
	usage.StaticRAMBytes = c.static - staticStart
	if err := c.checkStack(usage); err != nil {
		return nil, err
	}
	return c.resolve()
}

func (c *compiler) errorf(pos token.Pos, format string, args ...any) error {
	return fmt.Errorf("%s: %s", c.files.Position(pos), fmt.Sprintf(format, args...))
}

func (c *compiler) parse(paths []string) ([]*ast.File, error) {
	var files []*ast.File
	for _, path := range paths {
		file, err := parser.ParseFile(c.files, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		if file.Name.Name != "main" {
			return nil, c.errorf(file.Name.Pos(), "ROM sources must use package main")
		}
		for _, imported := range file.Imports {
			if imported.Name != nil && (imported.Name.Name == "." || imported.Name.Name == "_") {
				return nil, c.errorf(imported.Pos(), "unsupported import alias")
			}
		}
		var literalError error
		ast.Inspect(file, func(node ast.Node) bool {
			if literalError != nil {
				return false
			}
			if _, ok := node.(*ast.ImportSpec); ok {
				return false
			}
			if literal, ok := node.(*ast.BasicLit); ok {
				switch literal.Kind {
				case token.STRING, token.FLOAT, token.IMAG:
					literalError = c.errorf(literal.Pos(), "unsupported %s literal", literal.Kind)
				}
			}
			return true
		})
		if literalError != nil {
			return nil, literalError
		}
		files = append(files, file)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("Go ROM requires at least one source file")
	}
	return files, nil
}

func (c *compiler) register(declaration ast.Decl) error {
	switch decl := declaration.(type) {
	case *ast.FuncDecl:
		if decl.Name.Name == "init" || decl.Name.Name == "_" || decl.Recv != nil || decl.Body == nil {
			return c.errorf(decl.Pos(), "unsupported function declaration")
		}
		object := c.info.Defs[decl.Name].(*types.Func)
		signature := object.Type().(*types.Signature)
		if signature.TypeParams().Len() > 0 || signature.Variadic() || signature.Results().Len() > 1 {
			return c.errorf(decl.Pos(), "only non-generic functions with scalar parameters and at most one result are supported")
		}
		for _, tuple := range []*types.Tuple{signature.Params(), signature.Results()} {
			for i := 0; i < tuple.Len(); i++ {
				if !scalar(tuple.At(i).Type()) {
					return c.errorf(tuple.At(i).Pos(), "unsupported scalar type %s", tuple.At(i).Type())
				}
			}
		}
		if signature.Results().Len() == 1 && signature.Results().At(0).Name() != "" {
			return c.errorf(decl.Pos(), "named results are unsupported")
		}
		fn := &function{label: c.label(), pos: decl.Pos()}
		c.functions[object] = fn
		c.order = append(c.order, fn)
	case *ast.GenDecl:
		switch decl.Tok {
		case token.IMPORT:
			return nil
		case token.CONST:
			return c.checkConstants(decl)
		case token.VAR:
			for _, spec := range decl.Specs {
				if err := c.registerGlobal(spec.(*ast.ValueSpec)); err != nil {
					return err
				}
			}
		default:
			return c.errorf(decl.Pos(), "unsupported declaration %s", decl.Tok)
		}
	}
	return nil
}

func (c *compiler) checkConstants(decl *ast.GenDecl) error {
	for _, spec := range decl.Specs {
		for _, name := range spec.(*ast.ValueSpec).Names {
			typ := c.info.Defs[name].Type()
			if !scalar(typ) && typ != types.Typ[types.UntypedInt] && typ != types.Typ[types.UntypedBool] {
				return c.errorf(name.Pos(), "unsupported constant type %s", typ)
			}
		}
	}
	return nil
}

func scalar(typ types.Type) bool {
	return typ == types.Typ[types.Bool] || typ == types.Typ[types.Uint8] || typ == types.Typ[types.Uint16]
}

// Each scalar occupies a two-byte slot, including array elements.
func storageSize(typ types.Type) int {
	if scalar(typ) {
		return 2
	}
	if array, ok := typ.(*types.Array); ok && scalar(array.Elem()) && array.Len() <= (staticLimit-staticStart)/2 {
		return int(array.Len()) * 2
	}
	return -1
}

func (c *compiler) registerGlobal(spec *ast.ValueSpec) error {
	for index, name := range spec.Names {
		object := c.info.Defs[name].(*types.Var)
		size := storageSize(object.Type())
		if name.Name == "_" || size < 0 {
			return c.errorf(name.Pos(), "unsupported global %s of type %s", name.Name, object.Type())
		}
		if c.static+size > staticLimit {
			return c.errorf(name.Pos(), "static RAM exceeds %d bytes", staticLimit-staticStart)
		}
		c.storage[object] = storage{address: c.static}
		if index < len(spec.Values) {
			if err := c.globalValue(c.static, spec.Values[index]); err != nil {
				return err
			}
		}
		c.static += size
	}
	return nil
}

func (c *compiler) globalValue(address int, expr ast.Expr) error {
	if literal, ok := expr.(*ast.CompositeLit); ok {
		for index, item := range literal.Elts {
			if pair, ok := item.(*ast.KeyValueExpr); ok {
				return c.errorf(pair.Pos(), "keyed array initializers are unsupported")
			}
			value, err := c.constantValue(item)
			if err != nil {
				return err
			}
			c.data = append(c.data, initializer{address + index*2, value})
		}
		return nil
	}
	value, err := c.constantValue(expr)
	if err != nil {
		return err
	}
	c.data = append(c.data, initializer{address, value})
	return nil
}

func (c *compiler) constantValue(expr ast.Expr) (int, error) {
	value := c.info.Types[expr].Value
	if value != nil {
		if value.Kind() == constant.Bool {
			if constant.BoolVal(value) {
				return 1, nil
			}
			return 0, nil
		}
		if value.Kind() == constant.Int {
			n, ok := constant.Uint64Val(value)
			if ok && n <= 65535 {
				return int(n), nil
			}
		}
	}
	return 0, c.errorf(expr.Pos(), "expected a representable boolean or unsigned integer constant")
}

func (c *compiler) checkStack(usage *Usage) error {
	limit := stackTop - staticLimit
	if c.header {
		limit -= hudBytes
		usage.StaticRAMBytes += hudBytes
	}
	active := make(map[*function]bool)
	depths := make(map[*function]int)
	var visit func(*function) (int, error)
	visit = func(fn *function) (int, error) {
		if active[fn] {
			return 0, c.errorf(fn.pos, "recursive calls are unsupported")
		}
		if depth, ok := depths[fn]; ok {
			return depth, nil
		}
		active[fn] = true
		maximum := fn.temps
		for _, edge := range fn.calls {
			depth, err := visit(edge.target)
			if err != nil {
				return 0, err
			}
			maximum = max(maximum, edge.depth+depth)
		}
		delete(active, fn)
		depth := 4 + fn.frame + maximum // return address and saved IX
		usage.StackBudgetBytes = max(usage.StackBudgetBytes, depth+2)
		if depth+2 > limit {
			return 0, c.errorf(fn.pos, "stack needs %d bytes including NMI headroom, maximum %d", depth+2, limit)
		}
		depths[fn] = depth
		return depth, nil
	}
	for _, fn := range c.order {
		if _, err := visit(fn); err != nil {
			return err
		}
	}
	return nil
}
