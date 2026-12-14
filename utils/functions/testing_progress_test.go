package functions

import "testing"

func TestValidateTestingProgress(t *testing.T) {
	p := func(v int) *int { return &v }
	cases := []struct {
		name    string
		in      *int
		wantErr bool
	}{
		{"not sent", nil, false},
		{"automatic", p(TestingProgressAuto), false},
		{"zero", p(0), false},
		{"middle", p(55), false},
		{"full", p(100), false},
		{"negative", p(-2), true},
		{"over 100", p(101), true},
	}
	for _, c := range cases {
		err := ValidateTestingProgress(c.in)
		if (err != nil) != c.wantErr {
			t.Errorf("%s: err=%v, wantErr=%v", c.name, err, c.wantErr)
		}
	}
}
