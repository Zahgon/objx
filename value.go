package objx

// Value provides methods for extracting interface{} data in various
// types.
type Value struct {
	// data contains the raw data being managed by this Value
	data interface{}
}

// Data returns the raw data contained by this Value
func (v *Value) Data() interface{} {
	_ = "STUB: not implemented"

	// String returns the value always as a string
	return nil
}

func (v *Value) String() string { _ = "STUB: not implemented"; return "" }

// StringSlice returns the value always as a []string
func (v *Value) StringSlice(optionalDefault ...[]string) []string {
	_ = "STUB: not implemented"
	return nil
}
