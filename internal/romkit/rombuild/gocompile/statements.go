package gocompile

import (
	"go/ast"
	"go/token"
	"go/types"
)

type loopLabels struct {
	end  int
	post int
}

type body struct {
	*compiler
	fn    *function
	exit  int
	depth int
	loops []loopLabels
}

func (c *compiler) compileFunction(decl *ast.FuncDecl) error {
	object := c.info.Defs[decl.Name].(*types.Func)
	fn := c.functions[object]
	params := object.Type().(*types.Signature).Params()
	for i := 0; i < params.Len(); i++ {
		c.storage[params.At(i)] = storage{address: 4 + i*2, local: true}
	}

	var layoutError error
	ast.Inspect(decl.Body, func(node ast.Node) bool {
		if layoutError != nil {
			return false
		}
		name, ok := node.(*ast.Ident)
		if !ok {
			return true
		}
		object, ok := c.info.Defs[name].(*types.Var)
		if !ok {
			return true
		}
		size := storageSize(object.Type())
		if name.Name == "_" || size < 0 {
			layoutError = c.errorf(name.Pos(), "unsupported local %s of type %s", name.Name, object.Type())
			return false
		}
		fn.frame += size
		if fn.frame > stackTop-staticLimit-6 {
			layoutError = c.errorf(name.Pos(), "local variables exceed the stack budget")
			return false
		}
		c.storage[object] = storage{address: -fn.frame, local: true}
		return true
	})
	if layoutError != nil {
		return layoutError
	}

	b := body{compiler: c, fn: fn, exit: c.label()}
	c.bind(fn.label)
	c.prologue(fn.frame)
	if err := b.statement(decl.Body); err != nil {
		return err
	}
	c.bind(b.exit)
	c.epilogue()
	return nil
}

func (b *body) push(opcode byte) {
	b.emit(opcode)
	b.depth += 2
	b.fn.temps = max(b.fn.temps, b.depth)
}

func (b *body) pop(opcode byte) {
	b.emit(opcode)
	b.depth -= 2
}

func (b *body) statement(node ast.Stmt) error {
	switch stmt := node.(type) {
	case nil, *ast.EmptyStmt:
		return nil
	case *ast.BlockStmt:
		for _, inner := range stmt.List {
			if err := b.statement(inner); err != nil {
				return err
			}
		}
	case *ast.DeclStmt:
		decl, ok := stmt.Decl.(*ast.GenDecl)
		if !ok || (decl.Tok != token.VAR && decl.Tok != token.CONST) {
			return b.errorf(stmt.Pos(), "unsupported local declaration")
		}
		if decl.Tok == token.CONST {
			return b.checkConstants(decl)
		}
		for _, spec := range decl.Specs {
			value := spec.(*ast.ValueSpec)
			if len(value.Names) != 1 || len(value.Values) > 1 {
				return b.errorf(spec.Pos(), "declare one local variable at a time")
			}
			name := value.Names[0]
			if len(value.Values) == 1 {
				if err := b.assign(name, value.Values[0]); err != nil {
					return err
				}
			} else {
				if err := b.address(name); err != nil {
					return err
				}
				b.clearMemory(storageSize(b.info.Defs[name].Type()))
			}
		}
	case *ast.AssignStmt:
		if len(stmt.Lhs) != 1 || len(stmt.Rhs) != 1 || (stmt.Tok != token.ASSIGN && stmt.Tok != token.DEFINE) {
			return b.errorf(stmt.Pos(), "only single scalar = and := assignments are supported")
		}
		return b.assign(stmt.Lhs[0], stmt.Rhs[0])
	case *ast.IncDecStmt:
		// A byte slot always has a zero high byte. INC/DEC (HL)
		// wraps its low byte without a load, a temporary or a store.
		if b.typeOf(stmt.X) == types.Typ[types.Uint8] {
			op := byte(0x34)
			if stmt.Tok == token.DEC {
				op = 0x35
			}
			if id, ok := ast.Unparen(stmt.X).(*ast.Ident); ok {
				v, _ := b.info.ObjectOf(id).(*types.Var)
				if slot := b.storage[v]; slot.local && slot.indexed() {
					b.emit(0xdd, op, byte(slot.address))
					return nil
				}
			}
			if err := b.address(stmt.X); err != nil {
				return err
			}
			b.emit(op)
			return nil
		}
		if err := b.address(stmt.X); err != nil {
			return err
		}
		b.push(pushHL)
		b.loadValue()
		if stmt.Tok == token.INC {
			b.emit(0x23)
		} else {
			b.emit(0x2b)
		}
		b.truncate(b.typeOf(stmt.X))
		b.pop(popDE)
		b.storeValue()
	case *ast.ExprStmt:
		expression, ok := stmt.X.(*ast.CallExpr)
		if !ok {
			return b.errorf(stmt.Pos(), "expected a direct function call")
		}
		return b.functionCall(expression)
	case *ast.ReturnStmt:
		if len(stmt.Results) == 1 {
			if err := b.expression(stmt.Results[0]); err != nil {
				return err
			}
		}
		b.branch(jump, b.exit)
	case *ast.IfStmt:
		if err := b.statement(stmt.Init); err != nil {
			return err
		}
		otherwise, end := b.label(), b.label()
		if err := b.condition(stmt.Cond, jumpZ, otherwise); err != nil {
			return err
		}
		if err := b.statement(stmt.Body); err != nil {
			return err
		}
		if stmt.Else != nil {
			b.branch(jump, end)
		}
		b.bind(otherwise)
		if err := b.statement(stmt.Else); err != nil {
			return err
		}
		b.bind(end)
	case *ast.ForStmt:
		return b.forLoop(stmt)
	case *ast.BranchStmt:
		if stmt.Label != nil || len(b.loops) == 0 {
			return b.errorf(stmt.Pos(), "only unlabeled break and continue inside a loop are supported")
		}
		loop := b.loops[len(b.loops)-1]
		switch stmt.Tok {
		case token.BREAK:
			b.branch(jump, loop.end)
		case token.CONTINUE:
			b.branch(jump, loop.post)
		default:
			return b.errorf(stmt.Pos(), "unsupported branch %s", stmt.Tok)
		}
	default:
		return b.errorf(node.Pos(), "unsupported statement %T", node)
	}
	return nil
}

func (b *body) forLoop(stmt *ast.ForStmt) error {
	if err := b.statement(stmt.Init); err != nil {
		return err
	}
	start := b.label()
	loop := loopLabels{end: b.label(), post: b.label()}
	b.bind(start)
	if stmt.Cond != nil {
		if err := b.condition(stmt.Cond, jumpZ, loop.end); err != nil {
			return err
		}
	}
	b.loops = append(b.loops, loop)
	if err := b.statement(stmt.Body); err != nil {
		return err
	}
	b.loops = b.loops[:len(b.loops)-1]
	b.bind(loop.post)
	if err := b.statement(stmt.Post); err != nil {
		return err
	}
	b.branch(jump, start)
	b.bind(loop.end)
	return nil
}

func (b *body) condition(expr ast.Expr, opcode byte, destination int) error {
	// Branch directly on flags, including the intermediate tests in a
	// short-circuit condition. Folded expressions still use the normal path.
	expr = ast.Unparen(expr)
	if b.info.Types[expr].Value == nil {
		switch node := expr.(type) {
		case *ast.UnaryExpr:
			if node.Op == token.NOT {
				return b.condition(node.X, invertJump(opcode), destination)
			}
		case *ast.BinaryExpr:
			switch node.Op {
			case token.LAND, token.LOR:
				if (node.Op == token.LAND) == (opcode == jumpZ) {
					if err := b.condition(node.X, opcode, destination); err != nil {
						return err
					}
					return b.condition(node.Y, opcode, destination)
				}
				skip := b.label()
				if err := b.condition(node.X, invertJump(opcode), skip); err != nil {
					return err
				}
				if err := b.condition(node.Y, opcode, destination); err != nil {
					return err
				}
				b.bind(skip)
				return nil
			case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
				if err := b.expression(node.X); err != nil {
					return err
				}
				jumpIf, err := b.compare(node)
				if err != nil {
					return err
				}
				if opcode == jumpZ {
					jumpIf = invertJump(jumpIf)
				}
				b.branch(jumpIf, destination)
				return nil
			}
		}
	}
	if err := b.expression(expr); err != nil {
		return err
	}
	b.emit(0x7c, 0xb5) // LD A,H; OR L
	b.branch(opcode, destination)
	return nil
}

// Bit 3 distinguishes JP Z from JP NZ, and JP C from JP NC.
func invertJump(opcode byte) byte { return opcode ^ 0x08 }

func (b *body) assign(target, value ast.Expr) error {
	typ := b.typeOf(target)
	if id, ok := target.(*ast.Ident); ok && b.info.Defs[id] != nil {
		typ = b.info.Defs[id].Type()
	}
	if !scalar(typ) {
		return b.errorf(target.Pos(), "assignment requires a supported scalar destination")
	}
	// A named scalar has a fixed address or IX displacement. Calls on
	// the right preserve IX, so no temporary address is needed.
	if id, ok := target.(*ast.Ident); ok {
		v, _ := b.info.ObjectOf(id).(*types.Var)
		if slot, found := b.storage[v]; found && (!slot.local || slot.indexed()) {
			if err := b.expression(value); err != nil {
				return err
			}
			if slot.local {
				b.emit(0xdd, 0x75, byte(slot.address), 0xdd, 0x74, byte(slot.address+1))
			} else {
				b.word(0x22, slot.address) // LD (nn),HL
			}
			return nil
		}
	}
	if err := b.address(target); err != nil {
		return err
	}
	b.push(pushHL)
	if err := b.expression(value); err != nil {
		return err
	}
	b.pop(popDE)
	b.storeValue()
	return nil
}
