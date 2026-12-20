<?php
// todd's PHP parse (#283, #305). It reads a JSON object (key -> source) on
// stdin. For each source PHP can parse, it prints key -> lang.Parsed. todd
// runs it with php -r from the project root, through the exec prefix.
// Codeception's vendor brings nikic/php-parser.
require 'vendor/autoload.php';

use PhpParser\Node;
use PhpParser\Node\Stmt;

$parser = (new PhpParser\ParserFactory())->createForHostVersion();
$printer = new PhpParser\PrettyPrinter\Standard();
$hash = fn(array $nodes): string => hash('sha256', $printer->prettyPrint($nodes));

// noComments drops every comment but a declaration's docblock, so hashes see
// only code (Q85): reflection reads that docblock (getDocComment), and
// PHPUnit, Codeception and their extensions act on its tags; it stays as
// written. A comment at the end of a block is a statement of its own (Nop).
$noComments = new PhpParser\NodeTraverser(new class extends PhpParser\NodeVisitorAbstract {
    public function enterNode(Node $node)
    {
        $declaration = $node instanceof Stmt\ClassLike || $node instanceof Stmt\Function_ || $node instanceof Stmt\ClassMethod
            || $node instanceof Stmt\Property || $node instanceof Stmt\ClassConst || $node instanceof Stmt\EnumCase;
        $docs = $declaration && $node->getDocComment() ? [$node->getDocComment()] : [];
        // A promoted constructor property is a parameter, whose comments
        // the printer drops: its docblock goes with its method's, after its
        // name, so it stays the property's.
        if ($node instanceof Stmt\ClassMethod) {
            foreach ($node->params as $p) {
                if ($p->flags !== 0 && $p->getDocComment()) {
                    $docs[] = new PhpParser\Comment('// $' . $p->var->name);
                    $docs[] = $p->getDocComment();
                }
            }
        }
        $node->setAttribute('comments', $docs);
        return null;
    }

    public function leaveNode(Node $node)
    {
        return $node instanceof Stmt\Nop ? PhpParser\NodeVisitor::REMOVE_NODE : null;
    }
});

$out = [];
foreach (json_decode(stream_get_contents(STDIN), true) as $key => $src) {
    try {
        $stmts = $noComments->traverse($parser->parse($src));
    } catch (PhpParser\Error) {
        continue; // unparsable: absent
    }
    $skeleton = $imports = $funcs = [];
    // layout is the hash of each token of node, as its kind and its line
    // relative to node's first, as php-parser reads them: no whitespace, no
    // comments, no columns (#1648). With the kind, no token can change line
    // while each line keeps its count.
    $tokens = $parser->getTokens();
    $layout = fn(Node $node): string => hash('sha256', implode(' ', array_map(
        fn($t) => $t->id . ':' . ($t->line - $node->getStartLine()),
        array_filter(array_slice($tokens, $node->getStartTokenPos(), $node->getEndTokenPos() - $node->getStartTokenPos() + 1), fn($t) => !$t->isIgnorable()),
    )));
    // shape sorts the statements of a namespace (prefix: its name and "\").
    $shape = function (array $stmts, string $prefix) use (&$shape, &$skeleton, &$imports, &$funcs, $hash, $layout): void {
        foreach ($stmts as $s) {
            if ($s instanceof Stmt\Namespace_) {
                $skeleton[] = new Stmt\Namespace_($s->name);
                $shape($s->stmts, $s->name ? $s->name->toString() . '\\' : '');
            } elseif ($s instanceof Stmt\Use_ || $s instanceof Stmt\GroupUse) {
                $imports[] = $s;
            } elseif ($s instanceof Stmt\Function_) {
                $funcs[$prefix . $s->name] = ['Body' => $hash([$s]), 'Layout' => $layout($s), 'From' => $s->getStartLine(), 'To' => $s->getEndLine(), 'Implicit' => false];
            } elseif ($s instanceof Stmt\ClassLike) {
                $rest = clone $s;
                $rest->stmts = [];
                foreach ($s->stmts as $m) {
                    if ($m instanceof Stmt\ClassMethod) {
                        // A method may run with no call that names it: an interface, a parent, magic.
                        $funcs[$prefix . $s->name . '::' . $m->name] = ['Body' => $hash([$m]), 'Layout' => $layout($m), 'From' => $m->getStartLine(), 'To' => $m->getEndLine(), 'Implicit' => true];
                    } else {
                        $rest->stmts[] = $m;
                    }
                }
                $skeleton[] = $rest;
            } else {
                $skeleton[] = $s;
            }
        }
    };
    $shape($stmts, '');
    // lines maps each line of a statement to the line it starts on, as
    // Go's StatementLines (#260). A statement with inner statements owns its
    // header only: up to the end of its expressions (if, foreach, catch);
    // else, try and blocks own none. Declarations own no line.
    // ponytail: own rule, not php-code-coverage's; step 3 checks it against
    // the coverage XML.
    $lines = [];
    $own = function (array $nodes) use (&$own, &$lines): void {
        foreach ($nodes as $s) {
            if ($s instanceof Stmt\Namespace_ || $s instanceof Stmt\Function_ || $s instanceof Stmt\ClassMethod) {
                $own($s->stmts ?? []); // an abstract method has none
            } elseif ($s instanceof Stmt\ClassLike) {
                $own(array_filter($s->stmts, fn($m) => $m instanceof Stmt\ClassMethod));
            } elseif ($s instanceof Stmt && !($s instanceof Stmt\Use_ || $s instanceof Stmt\GroupUse || $s instanceof Stmt\Declare_)) {
                $inner = [];
                $head = 0; // the last line of its expressions
                foreach ($s->getSubNodeNames() as $name) {
                    foreach (is_array($s->$name) ? $s->$name : [$s->$name] as $c) {
                        if ($c instanceof Stmt) {
                            $inner[] = $c;
                        } elseif ($c instanceof Node) {
                            $head = max($head, $c->getEndLine());
                        }
                    }
                }
                for ($l = $s->getStartLine(), $end = $inner ? $head : $s->getEndLine(); $l <= $end; $l++) {
                    $lines[$l] = $s->getStartLine();
                }
                $own($inner);
            }
        }
    };
    $own($stmts);
    // The classes it declares and those it names, by full name, as
    // NameResolver resolves them (#286). It only sets attributes, so the
    // hashes see the code as written. Before withoutTests drops the tests.
    $classes = $names = [];
    $resolve = new PhpParser\NodeTraverser(new PhpParser\NodeVisitor\NameResolver(null, ['replaceNodes' => false]), new class($classes, $names) extends PhpParser\NodeVisitorAbstract {
        public function __construct(private array &$classes, private array &$names) {}

        public function enterNode(Node $node)
        {
            if ($node instanceof Stmt\ClassLike && $node->name !== null) {
                $this->classes[] = $node->namespacedName->toString();
            } elseif ($node instanceof Node\Name && $node->hasAttribute('resolvedName')) {
                $this->names[$node->getAttribute('resolvedName')->toString()] = true;
            }
            return null;
        }
    });
    $resolve->traverse($stmts);
    $names = array_keys($names);
    sort($names);
    // A test is a public method named test*, by the name NamedTestsCommand
    // runs. ponytail: no #[Test], @test or Cest yet; such a file has no
    // tests, and its check runs the affected tests instead.
    $tests = [];
    $withoutTests = new PhpParser\NodeTraverser(new class($tests, $hash) extends PhpParser\NodeVisitorAbstract {
        public function __construct(private array &$tests, private Closure $hash) {}

        public function leaveNode(Node $node)
        {
            if ($node instanceof Stmt\ClassMethod && $node->isPublic() && str_starts_with($node->name->toString(), 'test')) {
                $this->tests[$node->name->toString()] = ($this->hash)([$node]);
                return PhpParser\NodeVisitor::REMOVE_NODE;
            }
            return null;
        }
    });
    $nonTests = $hash($withoutTests->traverse($stmts));
    $out[$key] = [
        'Shape' => ['Skeleton' => $hash($skeleton), 'Imports' => $hash($imports), 'Funcs' => (object) $funcs, 'Classes' => $classes, 'Names' => $names],
        'Tests' => (object) $tests,
        'NonTests' => $nonTests,
        'Stmts' => (object) $lines,
    ];
}
echo json_encode((object) $out);
