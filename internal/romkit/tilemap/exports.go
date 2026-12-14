package tilemap

import (
	"encoding/binary"
	"fmt"
)

type Object string

const (
	NoObject Object = ""
	Spawn    Object = "spawn"
	Pickup   Object = "pickup"
)

func validateObject(solid bool, cell EntityCell) error {
	if cell.PickupFront && cell.Object != Pickup {
		return fmt.Errorf("pickupFront requires a pickup")
	}
	switch cell.Object {
	case NoObject:
		return nil
	case Spawn, Pickup:
		if solid {
			return fmt.Errorf("%s cannot occupy a solid cell", cell.Object)
		}
		return nil
	default:
		return fmt.Errorf("unknown object %q", cell.Object)
	}
}

const EnvironmentSize = 2 * Rows * Columns

func (layers Layers) EncodeEnvironment() []byte {
	data := make([]byte, 0, EnvironmentSize)
	for _, row := range layers.Environment {
		for _, cell := range row {
			data = binary.LittleEndian.AppendUint16(data, uint16(cell.Properties))
		}
	}
	return data
}

func ValidateEnvironment(data []byte) error {
	if len(data) != EnvironmentSize {
		return fmt.Errorf("environment requires %d bytes", EnvironmentSize)
	}
	for offset := 0; offset < len(data); offset += 2 {
		flags := Properties(binary.LittleEndian.Uint16(data[offset:]))
		if flags&^validProperties != 0 || flags&ConveyorLeft != 0 && flags&ConveyorRight != 0 {
			return fmt.Errorf("invalid environment bits at cell %d", offset/2)
		}
	}
	return nil
}

// EncodeEntities emits a count followed by four-byte records. IDs remain in the workspace.
func (layers Layers) EncodeEntities() []byte { return layers.EncodeEntityReferences(nil) }

func (layers Layers) EncodeEntityReferences(ids map[string]byte) []byte {
	data := binary.LittleEndian.AppendUint16(nil, uint16(len(layers.Placements)))
	for _, entry := range layers.Placements {
		kind := byte(1)
		if entry.Type == Pickup {
			kind = 2
		}
		data = binary.LittleEndian.AppendUint16(data, uint16(entry.Row*Columns+entry.Column))
		data = append(data, kind, ids[entry.DefinitionID])
	}
	return data
}

func ValidateEntities(data []byte) error {
	if len(data) < 2 || int(binary.LittleEndian.Uint16(data))*4+2 != len(data) {
		return fmt.Errorf("entities size does not match its record count")
	}
	for offset := 2; offset < len(data); offset += 4 {
		if binary.LittleEndian.Uint16(data[offset:]) >= Rows*Columns ||
			(data[offset+2] != 1 && data[offset+2] != 2) {
			return fmt.Errorf("invalid entity record %d", (offset-2)/4)
		}
	}
	return nil
}
