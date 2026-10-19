# Deny reasons start with a cause code

Every deny reason is `<cause>: <prose>`, the cause from a fixed, language-neutral list (Q54). The Claude hook output has only a reason string, and tests, the corpus and tools must compare why todd denied without reading prose (no string heuristics). `todd check` and `todd result` also give the cause as a JSON field; the hook keeps it as the prefix. Changing the prose is free; changing a code changes the contract.
