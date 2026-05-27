package objx

// Exclude returns a new Map with the keys in the specified []string
// excluded.
func (m Map) Exclude(exclude []string) Map { _ = "STUB: not implemented"; return *new(Map) }

// Copy creates a shallow copy of the Obj.
func (m Map) Copy() Map { _ = "STUB: not implemented"; return *new(Map) }

// Merge blends the specified map with a copy of this map and returns the result.
//
// Keys that appear in both will be selected from the specified map.
// This method requires that the wrapped object be a map[string]interface{}
func (m Map) Merge(merge Map) Map { _ = "STUB: not implemented"; return *new(Map) }

// MergeHere blends the specified map with this map and returns the current map.
//
// Keys that appear in both will be selected from the specified map. The original map
// will be modified. This method requires that
// the wrapped object be a map[string]interface{}
func (m Map) MergeHere(merge Map) Map { _ = "STUB: not implemented"; return *new(Map) }

// Transform builds a new Obj giving the transformer a chance
// to change the keys and values as it goes. This method requires that
// the wrapped object be a map[string]interface{}
func (m Map) Transform(transformer func(key string, value interface{}) (string, interface{})) Map {
	_ = "STUB: not implemented"
	return *new(Map)
}

// TransformKeys builds a new map using the specified key mapping.
//
// Unspecified keys will be unaltered.
// This method requires that the wrapped object be a map[string]interface{}
func (m Map) TransformKeys(mapping map[string]string) Map {
	_ = "STUB: not implemented"
	return *new(Map)
}

// Checks if a string slice contains a string
func contains(s []string, e string) bool { _ = "STUB: not implemented"; return false }
