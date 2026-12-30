package markdown

import (
	"testing"
)

// TODO: テストもうちょいちゃんとする

func TestParser_ParseTab(t *testing.T) {
	tests := map[string]struct {
		rows    []string
		wants   []*Markdown
		wantErr error
	}{
		"hyphen only": {
			[]string{
				"- aaabbb",
				"- cc",
				"	- bb",
			},
			[]*Markdown{
				{hierarchy: 1, text: "aaabbb"},
				{hierarchy: 1, text: "cc"},
				{hierarchy: 2, text: "bb"},
			},
			nil,
		},
		"sharp included": {
			[]string{
				"# aaabbb",
				"- cc",
				"- oo",
				"	- ff",
				"		- pp",
				"			* ooo",
				"- bb",
				"# kk",
				"+ ll",
				"	+ jj",
			},
			[]*Markdown{
				{hierarchy: 1, text: "aaabbb"},
				{hierarchy: 2, text: "cc"},
				{hierarchy: 2, text: "oo"},
				{hierarchy: 3, text: "ff"},
				{hierarchy: 4, text: "pp"},
				{hierarchy: 5, text: "ooo"},
				{hierarchy: 2, text: "bb"},
				{hierarchy: 1, text: "kk"},
				{hierarchy: 2, text: "ll"},
				{hierarchy: 3, text: "jj"},
			},
			nil,
		},
		"sharp included 2": {
			[]string{
				"- oo",
				"	- ff",
				"		- pp",
				"# aaabb",
				"- cc",
				"- oo",
				"	- ff",
				"		- pp",
				"- bb",
				"### kk",
				"- ll",
			},
			[]*Markdown{
				{hierarchy: 1, text: "oo"},
				{hierarchy: 2, text: "ff"},
				{hierarchy: 3, text: "pp"},
				{hierarchy: 1, text: "aaabb"},
				{hierarchy: 2, text: "cc"},
				{hierarchy: 2, text: "oo"},
				{hierarchy: 3, text: "ff"},
				{hierarchy: 4, text: "pp"},
				{hierarchy: 2, text: "bb"},
				{hierarchy: 1, text: "kk"},
				{hierarchy: 2, text: "ll"},
			},
			nil,
		},
	}

	for name, tt := range tests {
		parser := NewParser()

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			for i := range tt.rows {
				ret, err := parser.Parse(tt.rows[i])
				if err != tt.wantErr {
					t.Errorf("\ngot: \n%v\nwant: \n%v", err, tt.wantErr)
				}
				if *ret != *tt.wants[i] {
					t.Errorf("\ngot: \n%v\nwant: \n%v", ret, tt.wants[i])
				}
			}
		})
	}
}

func TestParser_ParseTwoSpaces(t *testing.T) {
	tests := map[string]struct {
		rows    []string
		wants   []*Markdown
		wantErr error
	}{
		"hyphen only": {
			[]string{
				"- aaabbb",
				"- cc",
				"  - bb",
			},
			[]*Markdown{
				{hierarchy: 1, text: "aaabbb"},
				{hierarchy: 1, text: "cc"},
				{hierarchy: 2, text: "bb"},
			},
			nil,
		},
		"sharp included": {
			[]string{
				"# aaabbb",
				"- cc",
				"- oo",
				"  - ff",
				"    - pp",
				"- bb",
				"# kk",
				"- ll",
			},
			[]*Markdown{
				{hierarchy: 1, text: "aaabbb"},
				{hierarchy: 2, text: "cc"},
				{hierarchy: 2, text: "oo"},
				{hierarchy: 3, text: "ff"},
				{hierarchy: 4, text: "pp"},
				{hierarchy: 2, text: "bb"},
				{hierarchy: 1, text: "kk"},
				{hierarchy: 2, text: "ll"},
			},
			nil,
		},
		"sharp included 2": {
			[]string{
				"- oo",
				"  - ff",
				"    - pp",
				"# aaabb",
				"- cc",
				"- oo",
				"  - ff",
				"    - pp",
				"- bb",
				"### kk",
				"- ll",
			},
			[]*Markdown{
				{hierarchy: 1, text: "oo"},
				{hierarchy: 2, text: "ff"},
				{hierarchy: 3, text: "pp"},
				{hierarchy: 1, text: "aaabb"},
				{hierarchy: 2, text: "cc"},
				{hierarchy: 2, text: "oo"},
				{hierarchy: 3, text: "ff"},
				{hierarchy: 4, text: "pp"},
				{hierarchy: 2, text: "bb"},
				{hierarchy: 1, text: "kk"},
				{hierarchy: 2, text: "ll"},
			},
			nil,
		},
	}

	for name, tt := range tests {
		parser := NewParser()

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			for i := range tt.rows {
				ret, err := parser.Parse(tt.rows[i])
				if err != tt.wantErr {
					t.Errorf("\ngot: \n%v\nwant: \n%v", err, tt.wantErr)
				}
				if *ret != *tt.wants[i] {
					t.Errorf("\ngot: \n%v\nwant: \n%v", ret, tt.wants[i])
				}
			}
		})
	}
}

func TestParser_ParseFourSpaces(t *testing.T) {
	tests := map[string]struct {
		rows    []string
		wants   []*Markdown
		wantErr error
	}{
		"hyphen only": {
			[]string{
				"- aaabbb",
				"- cc",
				"    - bb",
			},
			[]*Markdown{
				{hierarchy: 1, text: "aaabbb"},
				{hierarchy: 1, text: "cc"},
				{hierarchy: 2, text: "bb"},
			},
			nil,
		},
		"sharp included": {
			[]string{
				"# aaabbb",
				"- cc",
				"- oo",
				"    - ff",
				"        - pp",
				"- bb",
				"# kk",
				"- ll",
			},
			[]*Markdown{
				{hierarchy: 1, text: "aaabbb"},
				{hierarchy: 2, text: "cc"},
				{hierarchy: 2, text: "oo"},
				{hierarchy: 3, text: "ff"},
				{hierarchy: 4, text: "pp"},
				{hierarchy: 2, text: "bb"},
				{hierarchy: 1, text: "kk"},
				{hierarchy: 2, text: "ll"},
			},
			nil,
		},
		"sharp included 2": {
			[]string{
				"- oo",
				"    - ff",
				"        - pp",
				"# aaabb",
				"- cc",
				"- oo",
				"    - ff",
				"        - pp",
				"- bb",
				"### kk",
				"- ll",
			},
			[]*Markdown{
				{hierarchy: 1, text: "oo"},
				{hierarchy: 2, text: "ff"},
				{hierarchy: 3, text: "pp"},
				{hierarchy: 1, text: "aaabb"},
				{hierarchy: 2, text: "cc"},
				{hierarchy: 2, text: "oo"},
				{hierarchy: 3, text: "ff"},
				{hierarchy: 4, text: "pp"},
				{hierarchy: 2, text: "bb"},
				{hierarchy: 1, text: "kk"},
				{hierarchy: 2, text: "ll"},
			},
			nil,
		},
	}

	for name, tt := range tests {
		parser := NewParser()

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			for i := range tt.rows {
				ret, err := parser.Parse(tt.rows[i])
				if err != tt.wantErr {
					t.Errorf("\ngot: \n%v\nwant: \n%v", err, tt.wantErr)
				}
				if *ret != *tt.wants[i] {
					t.Errorf("\ngot: \n%v\nwant: \n%v", ret, tt.wants[i])
				}
			}
		})
	}
}

func TestParser_ParseTrimsTrailingWhitespace(t *testing.T) {
	tests := []struct {
		name string
		row  string
		want string
	}{
		{name: "spaces", row: "- a   ", want: "a"},
		{name: "tabs", row: "- a\t\t", want: "a"},
		{name: "spaces and tabs", row: "- a \t \t", want: "a"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewParser().Parse(tt.row)
			if err != nil {
				t.Fatalf("Parse(%q) returned error: %v", tt.row, err)
			}
			if got.text != tt.want {
				t.Errorf("Parse(%q).text = %q, want %q", tt.row, got.text, tt.want)
			}
		})
	}
}
