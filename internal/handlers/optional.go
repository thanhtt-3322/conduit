package handlers

import "encoding/json"

// optionalString phân biệt ba trường hợp trong JSON mà *string không làm được:
// không gửi field (Set=false), gửi null (Set=true, Value=nil), gửi chuỗi.
type optionalString struct {
	Set   bool
	Value *string
}

// UnmarshalJSON chỉ được gọi khi field có trong body, kể cả khi là null.
func (o *optionalString) UnmarshalJSON(b []byte) error {
	o.Set = true
	return json.Unmarshal(b, &o.Value)
}

// required dùng cho field không được null: null được coi như chuỗi rỗng.
func (o optionalString) required() *string {
	if !o.Set {
		return nil
	}
	s := o.orEmpty()
	return &s
}

func (o optionalString) orEmpty() string {
	if o.Value == nil {
		return ""
	}
	return *o.Value
}

// optionalStrings là bản cho mảng chuỗi.
type optionalStrings struct {
	Set   bool
	Value *[]string
}

// UnmarshalJSON chỉ được gọi khi field có trong body.
func (o *optionalStrings) UnmarshalJSON(b []byte) error {
	o.Set = true
	return json.Unmarshal(b, &o.Value)
}
