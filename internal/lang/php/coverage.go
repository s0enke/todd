package php

// coverageDriver picks the coverage driver for the runs after it (#849):
// pcov when php has it loaded, as php's exit code says, else Xdebug as
// before. covopts are php's options for a coverage run, also given to
// Infection for its own run of the tests. ponytail: a project root with a
// space in its path splits covopts.
const coverageDriver = `if php -r 'exit(extension_loaded("pcov") ? 0 : 1);'; then covopts="-d pcov.enabled=1 -d pcov.directory=$(pwd -P)"; else covopts=; export XDEBUG_MODE=coverage; fi
`
