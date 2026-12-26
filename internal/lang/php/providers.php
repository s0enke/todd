<?php
// todd's data-provider answer (#857, Q102): which lines of the project the
// data providers of each test method run. The test tool answers: for each
// test method of the suites, Codeception's own provider reading
// (Test\DataProvider::getDataForMethod) runs once inside a php-code-coverage
// driver window (pcov, else Xdebug, as coverageDriver loads it); todd reads
// no attribute or docblock. todd runs it from the project root:
//
//   answer <suites>: reads the asked lines from stdin and prints those a
//     provider ran, each with the tests using that provider, as
//     [{File, Line, Tests: [{Package, Test}]}].
//   credit <suites> <dir>: in the coverage XML in dir (--coverage-phpunit),
//     credits each line a provider ran to the tests using it that the run
//     had (index.xml's tests), so Infection runs them against its mutants.
//     It only adds covered-by nodes.
//
// ponytail: Cest providers (they get the actor) are left out.
[, $mode, $suites] = $argv + [2 => ''];
// Read before any code of the project runs, which could read stdin too.
$asked = $mode === 'answer' ? json_decode(file_get_contents('php://stdin'), true) : [];
if (!is_array($asked)) {
    fwrite(STDERR, "providers.php: no asked lines on stdin\n");
    exit(1);
}
require 'vendor/autoload.php';

use Codeception\Configuration;
use Codeception\Test\DataProvider;
use SebastianBergmann\CodeCoverage\Driver\Selector;
use SebastianBergmann\CodeCoverage\Filter;

$root = realpath(getcwd());

// $runs: file (from the root) -> line -> "Class:method" -> [Class, method],
// the test methods whose providers ran that line.
$runs = [];
$config = Configuration::config();
foreach ($suites === '' ? Configuration::suites() : explode(',', $suites) as $suite) {
    $loader = new Codeception\Test\Loader(['path' => Configuration::suiteSettings($suite, $config)['path']]);
    $loader->loadTests();
    $seen = [];
    foreach ($loader->getTests() as $t) {
        $tc = $t instanceof Codeception\Test\TestCaseWrapper ? $t->getTestCase() : $t;
        if (!$tc instanceof PHPUnit\Framework\TestCase) {
            continue; // a Cest: ponytail above
        }
        $class = get_class($tc);
        $method = $tc->name();
        if (isset($seen["$class:$method"])) {
            continue; // one test per data set: the method once (Q79)
        }
        $seen["$class:$method"] = true;
        $driver = (new Selector())->forLineCoverage(new Filter());
        $driver->start();
        try {
            $data = DataProvider::getDataForMethod(new ReflectionMethod($class, $method), new ReflectionClass($class));
        } catch (Throwable) {
            $data = null; // a provider that fails: the test fails too
        }
        $ran = $driver->stop()->lineCoverage();
        if ($data === null) {
            continue;
        }
        foreach ($ran as $file => $lines) {
            if (!str_starts_with($file, "$root/")) {
                continue;
            }
            foreach ($lines as $n => $status) {
                if ($status > 0) {
                    $runs[substr($file, strlen($root) + 1)][$n]["$class:$method"] = [$class, $method];
                }
            }
        }
    }
}

if ($mode === 'answer') {
    $out = [];
    foreach ($asked as $l) {
        $by = $runs[$l['File']][$l['Line']] ?? [];
        if ($by !== []) {
            ksort($by);
            $out[] = ['File' => $l['File'], 'Line' => $l['Line'], 'Tests' => array_map(fn($t) => ['Package' => $t[0], 'Test' => $t[1]], array_values($by))];
        }
    }
    echo json_encode($out, JSON_UNESCAPED_SLASHES), "\n";
    exit;
}

// credit
$dir = $argv[3];
$ns = 'https://schema.phpunit.de/coverage/1.0';
$index = new DOMDocument();
$index->load("$dir/index.xml");
$source = $index->getElementsByTagNameNS($ns, 'project')->item(0)->getAttribute('source');
$had = [];
foreach ($index->getElementsByTagNameNS($ns, 'test') as $test) {
    $had[$test->getAttribute('name')] = true;
}
foreach ($index->getElementsByTagNameNS($ns, 'file') as $entry) {
    $doc = new DOMDocument();
    $doc->load("$dir/" . $entry->getAttribute('href'));
    $file = $doc->getElementsByTagNameNS($ns, 'file')->item(0);
    $path = realpath($source . $file->getAttribute('path') . $file->getAttribute('name'));
    $lines = $path !== false && str_starts_with($path, "$root/") ? $runs[substr($path, strlen($root) + 1)] ?? [] : [];
    $coverage = $doc->getElementsByTagNameNS($ns, 'coverage')->item(0);
    $changed = false;
    foreach ($lines as $n => $by) {
        $line = null;
        foreach ($coverage->getElementsByTagNameNS($ns, 'line') as $l) {
            if ($l->getAttribute('nr') === (string) $n) {
                $line = $l;
            }
        }
        $have = [];
        foreach ($line ? $line->getElementsByTagNameNS($ns, 'covered') : [] as $c) {
            $have[$c->getAttribute('by')] = true;
        }
        foreach (array_keys($by) as $name) {
            if (!isset($had[$name]) || isset($have[$name])) {
                continue;
            }
            if ($line === null) {
                $line = $coverage->appendChild($doc->createElementNS($ns, 'line'));
                $line->setAttribute('nr', (string) $n);
            }
            $line->appendChild($doc->createElementNS($ns, 'covered'))->setAttribute('by', $name);
            $changed = true;
        }
    }
    if ($changed) {
        $doc->save("$dir/" . $entry->getAttribute('href'));
    }
}
