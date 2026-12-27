package handlers

import (
	"errors"
	"reflect"
	"testing"
)

// Con trỏ tới chuỗi rỗng phải bị từ chối, nil thì bỏ qua.
func TestValidatorOptionalFields(t *testing.T) {
	empty, name := "", "jake"
	v := NewValidator()

	if err := v.Validate(&userChanges{Username: &name}); err != nil {
		t.Fatalf("valid change: %v", err)
	}

	var ve *ValidationError
	err := v.Validate(&userChanges{Username: &empty, Email: &empty})
	if !errors.As(err, &ve) {
		t.Fatalf("err = %v, want ValidationError", err)
	}
	want := map[string][]string{"username": {"can't be blank"}, "email": {"can't be blank"}}
	if !reflect.DeepEqual(ve.Fields, want) {
		t.Errorf("fields = %v, want %v", ve.Fields, want)
	}
}
