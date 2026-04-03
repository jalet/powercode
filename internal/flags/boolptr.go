package flags

import "fmt"

// BoolPtr returns a pointer to the given bool value.
func BoolPtr(v bool) *bool {
	return &v
}

// BoolPtrValue is a pflag.Value implementation for a tri-state bool (*bool).
// Nil means "unset", non-nil means explicitly set.
type BoolPtrValue struct {
	Val **bool
}

// String implements pflag.Value.
func (b *BoolPtrValue) String() string {
	if *b.Val == nil {
		return ""
	}
	if **b.Val {
		return "true"
	}
	return "false"
}

// Set implements pflag.Value.
func (b *BoolPtrValue) Set(s string) error {
	switch s {
	case "true", "1", "yes":
		v := true
		*b.Val = &v
	case "false", "0", "no":
		v := false
		*b.Val = &v
	default:
		return fmt.Errorf("invalid boolean value %q: use true/false/1/0/yes/no", s)
	}
	return nil
}

// Type implements pflag.Value.
func (b *BoolPtrValue) Type() string {
	return "bool"
}
