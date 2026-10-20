import os, json, shutil
R=os.path.dirname(os.path.abspath(__file__))
base={
"go.mod":"module p\n\ngo 1.24\n",
"money.go":'''package p

import "fmt"

type Money struct{ Cents int }

func (m Money) String() string { return fmt.Sprintf("%d.%02d", m.Cents/100, m.Cents%100) }
''',
"calc.go":'''package p

func Sum(xs []int) int {
	total := 0
	for _, x := range xs {
		total += x
	}
	return total
}

func Double(xs []int) int {
	total := 0
	for _, x := range xs {
		total += x
	}
	return total * 2
}

func Area(w, h int) int { return w*h + 2 }

func Price(net int) int { return net + tax(net) }

func tax(n int) int { return n * 19 / 100 }

func unused() int { return 42 }
''',
"calc_test.go":'''package p

import "testing"

func TestSum(t *testing.T) {
	if Sum([]int{1, 2, 3}) != 6 || Sum(nil) != 0 {
		t.Fatal("sum")
	}
}

func TestDouble(t *testing.T) {
	if Double([]int{1, 2}) != 6 {
		t.Fatal("double")
	}
}

func TestArea(t *testing.T) {
	if Area(2, 3) != 8 || Area(1, 1) != 3 {
		t.Fatal("area")
	}
}

func TestPrice(t *testing.T) {
	if Price(100) != 119 || Price(0) != 0 {
		t.Fatal("price")
	}
}
''',
}
c=base["calc.go"]
def calc(old,new):
    assert old in c, old
    return c.replace(old,new)
sumfn='''func Sum(xs []int) int {
	total := 0
	for _, x := range xs {
		total += x
	}
	return total
}'''
doublefn='''func Double(xs []int) int {
	total := 0
	for _, x := range xs {
		total += x
	}
	return total * 2
}'''
S={
"01-format-and-comments":[{"calc.go":calc(sumfn,'''// Sum adds up xs.
func Sum(xs []int) int {
	total := 0 // running total
	for _, x := range xs { total += x }
	return total
}''')}],
"02-rename-local":[{"calc.go":calc(sumfn,sumfn.replace("total","sum").replace("_, x","_, v").replace("+= x","+= v"))}],
"03-rename-parameter":[{"calc.go":calc(sumfn,sumfn.replace("xs []int","values []int").replace("range xs","range values"))}],
"04-extract-expression":[{"calc.go":calc("func Area(w, h int) int { return w*h + 2 }","func Area(w, h int) int { return mul(w, h) + 2 }\n\nfunc mul(a, b int) int { return a * b }")}],
"05-extract-statements":[{"calc.go":calc(doublefn,'''func Double(xs []int) int {
	total := sumAll(xs)
	return total * 2
}

func sumAll(xs []int) int {
	total := 0
	for _, x := range xs {
		total += x
	}
	return total
}''')}],
"06-inline-function":[{"calc.go":calc("func Price(net int) int { return net + tax(net) }\n\nfunc tax(n int) int { return n * 19 / 100 }","func Price(net int) int { return net + net*19/100 }")}],
"07-delete-dead-code":[{"calc.go":calc("\nfunc unused() int { return 42 }\n","")}],
"08-extract-class-in-steps":[
  {"counter.go":'''package p

type counter struct{ n int }

func (c *counter) add(x int) { c.n += x }
'''},
  {"calc.go":calc(sumfn,'''func Sum(xs []int) int {
	var c counter
	for _, x := range xs {
		c.add(x)
	}
	return c.n
}''')}],
"10-logic-change":[{"calc.go":calc("\t\ttotal += x\n\t}\n\treturn total\n}","\t\ttotal -= x\n\t}\n\treturn total\n}")}],
"11-rename-captures-variable":[{"calc.go":calc(sumfn,sumfn.replace("_, x := range","_, total := range").replace("total += x","total += total"))}],
"12-rename-method-untested":[{"money.go":base["money.go"].replace(") String() string",") Str() string")}],
"13-add-untested-branch":[{"calc.go":calc("\ttotal := 0\n\tfor _, x := range xs {\n\t\ttotal += x\n\t}\n\treturn total\n}","\tif len(xs) > 100 {\n\t\treturn 0\n\t}\n\ttotal := 0\n\tfor _, x := range xs {\n\t\ttotal += x\n\t}\n\treturn total\n}")}],
}
shutil.rmtree(os.path.join(R,"base"),ignore_errors=True); shutil.rmtree(os.path.join(R,"sc"),ignore_errors=True)
for f,t in base.items():
    p=os.path.join(R,"base",f); os.makedirs(os.path.dirname(p),exist_ok=True); open(p,"w").write(t)
for name,steps in S.items():
    for i,step in enumerate(steps,1):
        for f,t in step.items():
            p=os.path.join(R,"sc",name,str(i),f); os.makedirs(os.path.dirname(p),exist_ok=True); open(p,"w").write(t)
print(len(S),"scenarios")
