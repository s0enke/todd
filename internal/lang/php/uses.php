<?php
// todd's declaration answer (#856, Q102): for each asked line of a class
// constant or a property default, the lines that use it, or the test
// methods that use it, read by the parser (nikic/php-parser from the
// project's vendor). A use in another declaration's value counts as that
// declaration's uses. The test methods are those Codeception's Loader loads
// for the suites, as providers.php reads them. It reads the asked lines from
// stdin and prints [{File, Line, Lines: [{File, Line}],
// Tests: [{Package, Test}]}]; a declaration nothing uses has neither. todd
// runs it from the project root: uses.php <suites>.
//
// It leaves a line out (no answer, as without it) where it cannot tell.
// ponytail: a php-parser before 5; a member read through an expression
// ($c->open, $c::X), as no types tell its class; a use under the tests dir
// outside a test method (setUp, a helper, a provider: providers.php could
// answer that one later); an interface's constant read through a class.

// Read before any code of the project runs, which could read stdin too.
$asked = json_decode(file_get_contents('php://stdin'), true);
if (!is_array($asked)) {
    fwrite(STDERR, "uses.php: no asked lines on stdin\n");
    exit(1);
}
require 'vendor/autoload.php';

use Codeception\Configuration;
use PhpParser\Node;
use PhpParser\Node\Expr;
use PhpParser\Node\Stmt;

if (!class_exists(Node\PropertyItem::class)) { // php-parser 5's name
    echo "[]\n";
    exit;
}
$root = realpath(getcwd());
[, $suites] = $argv + [1 => ''];

// $tests: "Class::method" of each test method Codeception loads.
$tests = [];
$config = Configuration::config();
foreach ($suites === '' ? Configuration::suites() : explode(',', $suites) as $suite) {
    $loader = new Codeception\Test\Loader(['path' => Configuration::suiteSettings($suite, $config)['path']]);
    $loader->loadTests();
    foreach ($loader->getTests() as $t) {
        $tc = $t instanceof Codeception\Test\TestCaseWrapper ? $t->getTestCase() : $t;
        if ($tc instanceof PHPUnit\Framework\TestCase) {
            $tests[get_class($tc) . '::' . $tc->name()] = true;
        }
    }
}
$testsDir = realpath(Configuration::testsDir());

// $decls: "Class::NAME" or "Class::$name" -> its file and lines.
// $uses: such a key, as a use names it -> ['line', file, line], ['test',
// class, method], ['decl', key] (in that declaration's value) or
// ['unknown'] (under the tests dir, outside a test method).
// $parents: class -> the class it extends. $foreign: the member names read
// through an expression.
$decls = $uses = $parents = $foreign = [];
$parser = (new PhpParser\ParserFactory())->createForHostVersion();
$files = new RecursiveIteratorIterator(new RecursiveCallbackFilterIterator(
    new RecursiveDirectoryIterator($root, FilesystemIterator::SKIP_DOTS),
    fn($f) => !$f->isDir() || ($f->getFilename() !== 'vendor' && !str_starts_with($f->getFilename(), '.')),
));
foreach ($files as $f) {
    if ($f->getExtension() !== 'php') {
        continue;
    }
    $path = $f->getPathname();
    try {
        $stmts = $parser->parse(file_get_contents($path));
    } catch (PhpParser\Error) {
        continue; // unparsable: its uses are not seen
    }
    $rel = substr($path, strlen($root) + 1);
    $inTests = $testsDir !== false && str_starts_with($path, "$testsDir/");
    $visitor = new class($rel, $inTests, $tests, $decls, $uses, $parents, $foreign) extends PhpParser\NodeVisitorAbstract {
        private ?string $class = null;
        private ?string $method = null; // the method we are in
        private ?string $decl = null; // the declaration whose value we are in
        private int $depth = 0; // of functions

        public function __construct(private string $rel, private bool $inTests, private array &$tests, private array &$decls,
            private array &$uses, private array &$parents, private array &$foreign) {}

        public function enterNode(Node $n)
        {
            if ($n instanceof Stmt\ClassLike) {
                $this->class = $n->namespacedName?->toString();
                if ($n instanceof Stmt\Class_ && $n->extends) {
                    $this->parents[$this->class] = $n->extends->getAttribute('resolvedName')->toString();
                }
            } elseif ($n instanceof Stmt\ClassConst && $this->class) {
                foreach ($n->consts as $c) {
                    $this->decls["$this->class::$c->name"] = [$this->rel, $c->getStartLine(), $c->getEndLine()];
                }
            } elseif ($n instanceof Stmt\Property && $this->class) {
                foreach ($n->props as $p) {
                    if ($p->default) {
                        $this->decls["$this->class::\$$p->name"] = [$this->rel, $p->getStartLine(), $p->getEndLine()];
                    }
                }
            } elseif ($n instanceof Node\Const_ || $n instanceof Node\PropertyItem) {
                $this->decl = $this->depth === 0 && $this->class ? "$this->class::" . ($n instanceof Node\PropertyItem ? '$' : '') . $n->name : null;
            } elseif ($n instanceof Node\FunctionLike) {
                $this->depth++;
                if ($n instanceof Stmt\ClassMethod && $this->depth === 1) {
                    $this->method = $n->name->toString();
                }
            } elseif ($n instanceof Expr\ClassConstFetch || $n instanceof Expr\StaticPropertyFetch) {
                $member = $n->name instanceof Node\Identifier ? $n->name->toString() : null; // VarLikeIdentifier is one
                $key = $member === null ? null : ($n instanceof Expr\StaticPropertyFetch ? '$' : '') . $member;
                $class = $n->class instanceof Node\Name ? $this->resolve($n->class) : null;
                if ($key !== null && $class === null) {
                    $this->foreign[$key] = true;
                } elseif ($key !== null) {
                    $this->use("$class::$key", $n);
                }
            } elseif ($n instanceof Expr\PropertyFetch || $n instanceof Expr\NullsafePropertyFetch) {
                if ($n->name instanceof Node\Identifier) {
                    if ($n->var instanceof Expr\Variable && $n->var->name === 'this' && $this->class) {
                        $this->use("$this->class::\$" . $n->name, $n);
                    } else {
                        $this->foreign['$' . $n->name] = true;
                    }
                }
            }
            return null;
        }

        public function leaveNode(Node $n)
        {
            if ($n instanceof Stmt\ClassLike) {
                $this->class = null;
            } elseif ($n instanceof Node\Const_ || $n instanceof Node\PropertyItem) {
                $this->decl = null;
            } elseif ($n instanceof Node\FunctionLike) {
                $this->depth--;
                if ($this->depth === 0) {
                    $this->method = null;
                }
            }
            return null;
        }

        private function resolve(Node\Name $name): ?string
        {
            $lower = $name->toLowerString();
            if ($lower === 'self' || $lower === 'static') {
                return $this->class;
            }
            if ($lower === 'parent') {
                return $this->parents[$this->class] ?? null;
            }
            return $name->getAttribute('resolvedName')?->toString();
        }

        private function use(string $key, Node $n): void
        {
            if ($this->decl !== null) {
                $this->uses[$key][] = ['decl', $this->decl];
            } elseif ($this->inTests && $this->method !== null && isset($this->tests["$this->class::$this->method"])) {
                $this->uses[$key][] = ['test', $this->class, $this->method];
            } elseif ($this->inTests) {
                $this->uses[$key][] = ['unknown'];
            } else {
                $this->uses[$key][] = ['line', $this->rel, $n->getStartLine()];
            }
        }
    };
    (new PhpParser\NodeTraverser(new PhpParser\NodeVisitor\NameResolver(null, ['replaceNodes' => false]), $visitor))->traverse($stmts);
}

// owner is the declaration a use's key names: its class's own, else an
// ancestor's.
$owner = function (string $key) use ($decls, $parents): ?string {
    [$class, $member] = explode('::', $key, 2);
    for (; $class !== null; $class = $parents[$class] ?? null) {
        if (isset($decls["$class::$member"])) {
            return "$class::$member";
        }
    }
    return null;
};
$by = []; // declaration -> its uses
foreach ($uses as $key => $list) {
    if (($d = $owner($key)) !== null) {
        $by[$d] = array_merge($by[$d] ?? [], $list);
    }
}

$out = [];
foreach ($asked as $l) {
    $at = null;
    foreach ($decls as $key => [$file, $from, $to]) {
        if ($file === $l['File'] && $l['Line'] >= $from && $l['Line'] <= $to) {
            $at = $key;
        }
    }
    if ($at === null) {
        continue; // no constant or property default: not this answer's
    }
    // Its uses, and those of the declarations whose values use it.
    $lines = $names = $seen = [];
    $known = true;
    for ($todo = [$at]; $todo !== [];) {
        $d = array_pop($todo);
        if (isset($seen[$d])) {
            continue;
        }
        $seen[$d] = true;
        if (isset($foreign[explode('::', $d, 2)[1]])) {
            $known = false;
        }
        foreach ($by[$d] ?? [] as $u) {
            match ($u[0]) {
                'line' => $lines["$u[1]:$u[2]"] = ['File' => $u[1], 'Line' => $u[2]],
                'test' => $names["$u[1]::$u[2]"] = ['Package' => $u[1], 'Test' => $u[2]],
                'decl' => $todo[] = $u[1],
                'unknown' => $known = false,
            };
        }
    }
    if ($known) {
        $lines = array_values($lines);
        usort($lines, fn($a, $b) => [$a['File'], $a['Line']] <=> [$b['File'], $b['Line']]);
        ksort($names);
        $out[] = ['File' => $l['File'], 'Line' => $l['Line'], 'Lines' => $lines, 'Tests' => array_values($names)];
    }
}
echo json_encode($out, JSON_UNESCAPED_SLASHES), "\n";
