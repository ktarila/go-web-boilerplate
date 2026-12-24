package cms

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// The enum of a block's type names each kind of content it has a field for.
func TestEveryKindOfBlockIsNamed(t *testing.T) {
	block := reflect.TypeFor[Block]()
	kind, _ := block.FieldByName("Type")
	named := strings.Split(kind.Tag.Get("enum"), ",")
	var held []string
	for i := range block.NumField() {
		if block.Field(i).Type.Implements(reflect.TypeFor[content]()) {
			name, _, _ := strings.Cut(block.Field(i).Tag.Get("json"), ",")
			held = append(held, name)
		}
	}
	slices.Sort(named)
	slices.Sort(held)
	if !slices.Equal(named, held) {
		t.Errorf("Type names %v, and the block can hold %v", named, held)
	}
}
