<?php
// The image's Composer autoloader with the fixture's PSR-4 entry, as a
// project's own vendor/ would load src/: lazily, on first use.
$loader = require '/opt/todd-php/vendor/autoload.php';
$loader->addPsr4('Kata\\', __DIR__ . '/../src/');
return $loader;
