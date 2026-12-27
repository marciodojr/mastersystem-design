package gocompile

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Both bytes must fit the signed IX displacement.
func (s storage) indexed() bool { return s.address >= -128 && s.address <= 126 }

func (b *body) typeOf(expr ast.Expr) types.Type {
	return b.info.Types[expr].Type
}

func (b *body) truncate(typ types.Type) {
	if typ == types.Typ[types.Uint8] {
		b.emit(0x26, 0x00) // LD H,0
	}
}

// All scalar expression results are returned in HL.
func (b *body) expression(expr ast.Expr) error {
	typ := b.typeOf(expr)
	if !scalar(typ) && typ != types.Typ[types.UntypedInt] && typ != types.Typ[types.UntypedBool] {
		return b.errorf(expr.Pos(), "unsupported expression type %s", typ)
	}
	if b.info.Types[expr].Value != nil {
		n, err := b.constantValue(expr)
		if err != nil {
			return err
		}
		b.word(loadHL, n)
		return nil
	}
	switch node := expr.(type) {
	case *ast.ParenExpr:
		return b.expression(node.X)
	case *ast.Ident, *ast.IndexExpr:
		// Scalar slots are little-endian words, including bool and uint8.
		// Both bytes of a local must fit the signed IX displacement.
		if id, ok := node.(*ast.Ident); ok {
			v, _ := b.info.ObjectOf(id).(*types.Var)
			if slot, found := b.storage[v]; found {
				if !slot.local {
					b.word(0x2a, slot.address) // LD HL,(nn)
					return nil
				}
				if slot.indexed() {
					b.emit(0xdd, 0x6e, byte(slot.address), 0xdd, 0x66, byte(slot.address+1))
					return nil
				}
			}
		}

		if err := b.address(node); err != nil {
			return err
		}
		b.loadValue()
	case *ast.UnaryExpr:
		return b.unary(node)
	case *ast.BinaryExpr:
		return b.binary(node)
	case *ast.CallExpr:
		if b.info.Types[node.Fun].IsType() {
			if err := b.expression(node.Args[0]); err != nil {
				return err
			}
			b.truncate(typ)
			return nil
		}
		return b.functionCall(node)
	default:
		return b.errorf(expr.Pos(), "unsupported expression %T", expr)
	}
	return nil
}

// address leaves the address of a variable or fixed-array element in HL.
func (b *body) address(expr ast.Expr) error {
	switch node := expr.(type) {
	case *ast.ParenExpr:
		return b.address(node.X)
	case *ast.Ident:
		object, ok := b.info.ObjectOf(node).(*types.Var)
		location, found := b.storage[object]
		if !ok || !found {
			return b.errorf(expr.Pos(), "expected a variable with allocated storage")
		}
		if location.local {
			b.emit(0xdd) // PUSH IX
			b.push(0xe5)
			b.pop(popHL)
			b.word(loadDE, location.address)
			b.emit(0x19) // ADD HL,DE
		} else {
			b.word(loadHL, location.address)
		}
	case *ast.IndexExpr:
		array, ok := b.typeOf(node.X).(*types.Array)
		if !ok || !scalar(array.Elem()) {
			return b.errorf(expr.Pos(), "indexing requires a fixed array of scalars")
		}
		if b.info.Types[node.Index].Value != nil {
			index, err := b.constantValue(node.Index)
			if err != nil {
				return err
			}
			if err := b.address(node.X); err != nil {
				return err
			}
			if index != 0 {
				b.word(loadDE, index*2)
				b.emit(0x19)
			}
			return nil
		}
		if err := b.expression(node.Index); err != nil {
			return err
		}
		b.word(loadDE, int(array.Len()))
		b.emit(0xb7, 0xed, 0x52) // OR A; SBC HL,DE
		b.branch(jumpNC, b.trap)
		b.emit(0x19, 0x29) // restore original index, multiply by the slot width
		b.push(pushHL)
		if err := b.address(node.X); err != nil {
			return err
		}
		b.pop(popDE)
		b.emit(0x19)
	default:
		return b.errorf(expr.Pos(), "unsupported assignment or storage expression")
	}
	return nil
}

func (b *body) loadValue() {
	b.emit(0x5e, 0x23, 0x56, 0xeb) // LD E,(HL); INC HL; LD D,(HL); EX DE,HL
}

func (b *body) storeValue() {
	b.emit(0x7d, 0x12, 0x13, 0x7c, 0x12) // Store L then H at DE
}

func (b *body) unary(expr *ast.UnaryExpr) error {
	if err := b.expression(expr.X); err != nil {
		return err
	}
	switch expr.Op {
	case token.ADD:
	case token.SUB:
		b.emit(0xeb)
		b.word(loadHL, 0)
		b.emit(0xb7, 0xed, 0x52)
	case token.XOR:
		b.emit(0x7d, 0x2f, 0x6f, 0x7c, 0x2f, 0x67)
	case token.NOT:
		b.emit(0x7c, 0xb5)
		b.boolean(jumpZ)
	default:
		return b.errorf(expr.Pos(), "unsupported unary operator %s", expr.Op)
	}
	b.truncate(b.typeOf(expr))
	return nil
}

func (b *body) binary(expr *ast.BinaryExpr) error {
	if err := b.expression(expr.X); err != nil {
		return err
	}
	switch expr.Op {
	case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
		jumpIf, err := b.compare(expr)
		if err != nil {
			return err
		}
		b.boolean(jumpIf)
		return nil
	case token.LAND, token.LOR:
		end := b.label()
		b.emit(0x7c, 0xb5)
		if expr.Op == token.LAND {
			b.branch(jumpZ, end)
		} else {
			b.branch(jumpNZ, end)
		}
		if err := b.expression(expr.Y); err != nil {
			return err
		}
		b.bind(end)
		return nil
	}

	if b.info.Types[expr.Y].Value != nil {
		n, err := b.constantValue(expr.Y)
		if err != nil {
			return err
		}
		if b.immediate(expr, n) {
			return nil
		}
	}
	if err := b.rightOperand(expr.Y); err != nil {
		return err
	}
	switch expr.Op {
	case token.ADD:
		b.emit(0x19)
	case token.SUB:
		b.emit(0xb7, 0xed, 0x52)
	case token.AND:
		b.emit(0x7d, 0xa3, 0x6f, 0x7c, 0xa2, 0x67)
	case token.OR:
		b.emit(0x7d, 0xb3, 0x6f, 0x7c, 0xb2, 0x67)
	case token.XOR:
		b.emit(0x7d, 0xab, 0x6f, 0x7c, 0xaa, 0x67)
	case token.AND_NOT:
		b.emit(0x7b, 0x2f, 0xa5, 0x6f, 0x7a, 0x2f, 0xa4, 0x67)
	default:
		return b.errorf(expr.Pos(), "unsupported binary operator %s", expr.Op)
	}
	b.truncate(b.typeOf(expr))
	return nil
}

// Byte results are zero-extended in HL. Immediate ALU operations
// wrap in A and leave H at zero, so no word operand or mask is needed.
func (b *body) immediate(expr *ast.BinaryExpr, n int) bool {
	if b.typeOf(expr) == types.Typ[types.Uint16] {
		if expr.Op != token.ADD && expr.Op != token.SUB {
			return false
		}
		if expr.Op == token.SUB {
			n = -n
		}
		// Addition modulo 65536 also implements subtraction.
		switch n {
		case 0:
		case 1:
			b.emit(0x23)
		case -1:
			b.emit(0x2b)
		default:
			b.word(loadDE, n)
			b.emit(0x19)
		}
		return true
	}
	var op byte
	switch expr.Op {
	case token.ADD:
		op = 0xc6
	case token.SUB:
		op = 0xd6
	case token.AND:
		op = 0xe6
	case token.AND_NOT:
		op = 0xe6
		n = ^n
	case token.OR:
		op = 0xf6
	case token.XOR:
		op = 0xee
	default:
		return false
	}
	b.emit(0x7d, op, byte(n), 0x6f) // LD A,L; op n; LD L,A
	return true
}

// Leave the left operand in HL and load the right operand into DE.
func (b *body) rightOperand(expr ast.Expr) error {
	if b.info.Types[expr].Value != nil {
		n, err := b.constantValue(expr)
		if err != nil {
			return err
		}
		b.word(loadDE, n)
		return nil
	}
	if id, ok := ast.Unparen(expr).(*ast.Ident); ok {
		v, _ := b.info.ObjectOf(id).(*types.Var)
		if slot, found := b.storage[v]; found && !slot.local {
			b.emit(0xed)
			b.word(0x5b, slot.address) // LD DE,(nn)
			return nil
		}
	}
	b.push(pushHL)
	if err := b.expression(expr); err != nil {
		return err
	}
	b.emit(0xeb) // EX DE,HL
	b.pop(popHL)
	return nil
}

// The left operand is in HL. Leave the comparison in the flags and
// return the conditional jump for a true result.
func (b *body) compare(expr *ast.BinaryExpr) (byte, error) {
	reverse := expr.Op == token.GTR || expr.Op == token.LEQ
	if b.typeOf(expr.X) == types.Typ[types.Uint8] && b.info.Types[expr.Y].Value != nil {
		// Go has already checked that the right operand fits in a byte.
		n, err := b.constantValue(expr.Y)
		if err != nil {
			return 0, err
		}
		if reverse {
			b.emit(0x3e, byte(n), 0xbd) // LD A,n; CP L
		} else {
			b.emit(0x7d, 0xfe, byte(n)) // LD A,L; CP n
		}
	} else {
		if err := b.rightOperand(expr.Y); err != nil {
			return 0, err
		}
		if reverse {
			b.emit(0xeb) // EX DE,HL
		}
		b.emit(0xb7, 0xed, 0x52) // OR A; SBC HL,DE
	}
	switch expr.Op {
	case token.EQL:
		return jumpZ, nil
	case token.NEQ:
		return jumpNZ, nil
	case token.LSS, token.GTR:
		return jumpC, nil
	default:
		return jumpNC, nil
	}
}

func (b *body) boolean(whenTrue byte) {
	done := b.label()
	b.word(loadHL, 1) // LD HL preserves comparison flags.
	b.branch(whenTrue, done)
	b.emit(0x2b) // DEC HL
	b.bind(done)
}

// Simple arguments can be pushed directly in reverse stack order. Keep
// left-to-right evaluation when a call may change state or an index may trap.
func (b *body) canPushArguments(args []ast.Expr) bool {
	if len(args) < 2 {
		return true
	}
	for _, arg := range args {
		safe := true
		ast.Inspect(arg, func(n ast.Node) bool {
			switch v := n.(type) {
			case *ast.CallExpr:
				if !b.info.Types[v.Fun].IsType() {
					safe = false
				}
			case *ast.IndexExpr:
				safe = false
			}
			return safe
		})
		if !safe {
			return false
		}
	}
	return true
}

func (b *body) functionCall(expr *ast.CallExpr) error {
	var object types.Object
	switch callee := ast.Unparen(expr.Fun).(type) {
	case *ast.Ident:
		object = b.info.Uses[callee]
	case *ast.SelectorExpr:
		object = b.info.Uses[callee.Sel]
	}
	fn, ok := object.(*types.Func)
	target := b.functions[fn]
	if !ok || target == nil {
		return b.errorf(expr.Pos(), "unsupported call target")
	}

	direct := b.canPushArguments(expr.Args)
	bytes := len(expr.Args) * 2
	if !direct {
		b.word(loadHL, -bytes)
		b.emit(0x39, 0xf9) // ADD HL,SP; LD SP,HL
		b.depth += bytes
		b.fn.temps = max(b.fn.temps, b.depth)
	}
	parameters := fn.Type().(*types.Signature).Params()
	for i := range expr.Args {
		index := i
		if direct {
			index = len(expr.Args) - 1 - i
		}
		argument := expr.Args[index]
		if _, handle := parameters.At(index).Type().(*types.Named); handle {
			name, ok := ast.Unparen(argument).(*ast.Ident)
			if !ok {
				return b.errorf(argument.Pos(), "expected a named manifest asset")
			}
			asset, ok := b.assets[b.info.Uses[name]]
			if !ok {
				return b.errorf(argument.Pos(), "expected a named manifest asset")
			}
			if asset.trackAddress != 0 {
				b.word(loadHL, asset.trackAddress)
			} else {
				b.branch(loadHL, asset.label)
			}
		} else if err := b.expression(argument); err != nil {
			return err
		}
		if direct {
			b.push(pushHL)
			continue
		}
		b.emit(0xeb) // Move the result into DE.
		b.word(loadHL, index*2)
		b.emit(0x39, 0x73, 0x23, 0x72) // ADD HL,SP; store DE little-endian
	}
	b.fn.calls = append(b.fn.calls, functionCall{target: target, depth: b.depth})
	b.branch(call, target.label)
	for range expr.Args {
		b.pop(popBC)
	}
	return nil
}
