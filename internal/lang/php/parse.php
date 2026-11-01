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

// noComments drops every comment, so hashes see only code. A comment at the
// end of a block is a statement of its own (Nop).
$noComments = new PhpParser\NodeTraverser(new class extends PhpParser\NodeVisitorAbstract {
    public function enterNode(Node $node)
    {
        $node->setAttribute('comments', []);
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
    // shape sorts the statements of a namespace (prefix: its name and "\").
    $shape = function (array $stmts, string $prefix) use (&$shape, &$skeleton, &$imports, &$funcs, $hash): void {
        foreach ($stmts as $s) {
            if ($s instanceof Stmt\Namespace_) {
                $skeleton[] = new Stmt\Namespace_($s->name);
                $shape($s->stmts, $s->name ? $s->name->toString() . '\\' : '');
            } elseif ($s instanceof Stmt\Use_ || $s instanceof Stmt\GroupUse) {
                $imports[] = $s;
            } elseif ($s instanceof Stmt\Function_) {
                $funcs[$prefix . $s->name] = ['Body' => $hash([$s]), 'From' => $s->getStartLine(), 'To' => $s->getEndLine(), 'Implicit' => false];
            } elseif ($s instanceof Stmt\ClassLike) {
                $rest = clone $s;
                $rest->stmts = [];
                foreach ($s->stmts as $m) {
                    if ($m instanceof Stmt\ClassMethod) {
                        // A method may run with no call that names it: an interface, a parent, magic.
                        $funcs[$prefix . $s->name . '::' . $m->name] = ['Body' => $hash([$m]), 'From' => $m->getStartLine(), 'To' => $m->getEndLine(), 'Implicit' => true];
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
        'Shape' => ['Skeleton' => $hash($skeleton), 'Imports' => $hash($imports), 'Funcs' => (object) $funcs],
        'Tests' => (object) $tests,
        'NonTests' => $nonTests,
    ];
}
echo json_encode((object) $out);
