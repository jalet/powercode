package flags

import "testing"

func TestBoolPtrValue_Nil(t *testing.T) {
	var p *bool
	v := &BoolPtrValue{Val: &p}
	if v.String() != "" {
		t.Errorf("expected empty string for nil, got %q", v.String())
	}
}

func TestBoolPtrValue_True(t *testing.T) {
	var p *bool
	v := &BoolPtrValue{Val: &p}
	if err := v.Set("true"); err != nil {
		t.Fatal(err)
	}
	if p == nil || !*p {
		t.Error("expected *true")
	}
}

func TestBoolPtrValue_False(t *testing.T) {
	var p *bool
	v := &BoolPtrValue{Val: &p}
	if err := v.Set("false"); err != nil {
		t.Fatal(err)
	}
	if p == nil || *p {
		t.Error("expected *false")
	}
}

func TestBoolPtrValue_Aliases(t *testing.T) {
	cases := []struct {
		input    string
		expected bool
	}{
		{"1", true},
		{"yes", true},
		{"0", false},
		{"no", false},
	}
	for _, tc := range cases {
		var p *bool
		v := &BoolPtrValue{Val: &p}
		if err := v.Set(tc.input); err != nil {
			t.Errorf("Set(%q) error: %v", tc.input, err)
			continue
		}
		if p == nil || *p != tc.expected {
			t.Errorf("Set(%q): expected %v", tc.input, tc.expected)
		}
	}
}

func TestBoolPtrValue_Invalid(t *testing.T) {
	var p *bool
	v := &BoolPtrValue{Val: &p}
	if err := v.Set("maybe"); err == nil {
		t.Error("expected error for invalid value")
	}
}

func TestBoolPtr_Helper(t *testing.T) {
	p := BoolPtr(true)
	if p == nil || !*p {
		t.Error("BoolPtr(true) should return non-nil *true")
	}
}
