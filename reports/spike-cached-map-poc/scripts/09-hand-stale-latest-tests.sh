export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
cat >> internal/runport/cached/maprules_test.go <<'GO'

// testsOf is a tree with one test file, its TestAdd of source add.
func testsOf(hash, add string) covcache.Tree {
	return covcache.Tree{
		Files: map[string]string{"calc.go": "a", "calc_test.go": hash},
		Tests: map[string]covcache.TestFile{"calc_test.go": {Tests: map[string]string{"TestAdd": add, "TestSub": "s"}}},
	}
}

// A stale unit: only it runs, the kept map keeps the other, the merged map
// is the latest, and the line says "stale" with the cause.
func TestMapRunsStaleUnits(t *testing.T) {
	root, add := project(t), lang.Unit{Package: "p", Test: "TestAdd"}
	kept := two
	kept.Packages = map[string]string{"p": "."}
	if err := covcache.Save(root, covcache.Cache{Tree: testsOf("t1", "1"), Map: kept}); err != nil {
		t.Fatal(err)
	}
	now := testsOf("t2", "2")
	run := &fakeRun{now: now, cov: lang.CoverageMap{Units: []lang.Unit{add}, Packages: kept.Packages}}
	m, ran, _, problem := Map(run, root, nil, false)
	if problem != "" || len(ran) != 1 || len(m.Units) != 2 {
		t.Fatalf("Map = %v, %v, %q", m, ran, problem)
	}
	if want := [][]lang.Unit{{add}}; !reflect.DeepEqual(run.asked, want) {
		t.Errorf("asked = %v, want %v", run.asked, want)
	}
	if latest, ok := covcache.Load(root); !ok || !reflect.DeepEqual(latest.Tree.Files, now.Files) || len(latest.Map.Units) != 2 {
		t.Errorf("latest map = %v, %v", latest, ok)
	}
	if len(run.lines) != 1 || !slices.Contains(run.lines[0], any("stale")) || !slices.Contains(run.lines[0], any("by_test")) {
		t.Errorf("lines = %v", run.lines)
	}
}

// The latest map is the map of the tree asked last: a tree asked again
// runs nothing, and its kept map is the latest again.
func TestMapOfTheTreeAskedLastIsLatest(t *testing.T) {
	root, other := project(t), covcache.Tree{Files: map[string]string{"calc.go": "b"}}
	for _, now := range []covcache.Tree{tree, other} {
		if _, _, _, problem := Map(&fakeRun{now: now, cov: two}, root, nil, true); problem != "" {
			t.Fatal(problem)
		}
	}
	if latest, _ := covcache.Load(root); !reflect.DeepEqual(latest.Tree.Files, other.Files) {
		t.Fatalf("latest map is of %v, want %v", latest.Tree.Files, other.Files)
	}
	run := &fakeRun{now: tree}
	if _, _, _, problem := Map(run, root, nil, false); problem != "" || len(run.asked) != 0 {
		t.Fatalf("problem = %q, asked = %v", problem, run.asked)
	}
	if latest, _ := covcache.Load(root); !reflect.DeepEqual(latest.Tree.Files, tree.Files) {
		t.Errorf("latest map is of %v, want %v", latest.Tree.Files, tree.Files)
	}
}
GO
