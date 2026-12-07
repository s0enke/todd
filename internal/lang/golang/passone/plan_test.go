package main

import "testing"

// render wraps each mutant's site in a run-time switch on toddMutant, keeping
// the original as the default. An expression site becomes a called closure
// that returns the mutated value for its case and the original otherwise; a
// statement, block or clause site becomes an if/else, with the block and
// clause kinds set off by their own newlines. Two mutants on one site share
// one switch; sites at different places each get their own, in source order.
func TestRender(t *testing.T) {
	for _, tc := range []struct {
		name  string
		src   string
		sites []*site
		want  string
	}{
		{
			name:  "expr",
			src:   "x := a > b\n",
			sites: []*site{{n: 1, kind: "expr", start: 5, end: 10, typ: "bool", mutated: "a <= b"}},
			want:  "x := func() bool {\nswitch toddMutant {\ncase 1:\nreturn a <= b\n}\nreturn a > b\n}()\n",
		},
		{
			name: "expr two mutants on one site",
			src:  "x := a > b\n",
			sites: []*site{
				{n: 1, kind: "expr", start: 5, end: 10, typ: "bool", mutated: "a <= b"},
				{n: 2, kind: "expr", start: 5, end: 10, typ: "bool", mutated: "a >= b"},
			},
			want: "x := func() bool {\nswitch toddMutant {\ncase 1:\nreturn a <= b\ncase 2:\nreturn a >= b\n}\nreturn a > b\n}()\n",
		},
		{
			name:  "stmt",
			src:   "\ts++\n",
			sites: []*site{{n: 3, kind: "stmt", start: 1, end: 4, mutated: "s--"}},
			want:  "\tif toddMutant == 3 {\ns--\n} else {\ns++\n}\n",
		},
		{
			name: "stmt two mutants on one site",
			src:  "\ts++\n",
			sites: []*site{
				{n: 3, kind: "stmt", start: 1, end: 4, mutated: "s--"},
				{n: 5, kind: "stmt", start: 1, end: 4, mutated: "s += 2"},
			},
			want: "\tif toddMutant == 3 {\ns--\n} else if toddMutant == 5 {\ns += 2\n} else {\ns++\n}\n",
		},
		{
			name:  "block",
			src:   "{x}",
			sites: []*site{{n: 4, kind: "block", start: 1, end: 2, mutated: "y"}},
			want:  "{\nif toddMutant == 4 {\ny\n} else {\nx\n}\n}",
		},
		{
			name: "two sites in source order",
			src:  "a > b; c < d\n",
			sites: []*site{
				{n: 1, kind: "expr", start: 0, end: 5, typ: "bool", mutated: "a <= b"},
				{n: 2, kind: "expr", start: 7, end: 12, typ: "bool", mutated: "c <= d"},
			},
			want: "func() bool {\nswitch toddMutant {\ncase 1:\nreturn a <= b\n}\nreturn a > b\n}()" +
				"; " + "func() bool {\nswitch toddMutant {\ncase 2:\nreturn c <= d\n}\nreturn c < d\n}()" + "\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := render([]byte(tc.src), 0, len(tc.src), groupsOf(tc.sites))
			if got != tc.want {
				t.Errorf("render =\n%q\nwant\n%q", got, tc.want)
			}
		})
	}
}
