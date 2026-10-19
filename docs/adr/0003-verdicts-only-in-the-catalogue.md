# Expected verdicts live only in the catalogue

A scenario's expected verdict, cause and result after each step are written once, in the language-neutral catalogue. Fixtures hold only files and changes, never expectations, so two languages cannot disagree on what todd should do with the same TDD step. A language where a scenario does not fit opts out with a reason; it cannot override the verdict. A step waiting for a rule is marked pending in the catalogue, and the tree still follows the catalogue's verdict so later steps stay checked.
