// Reads Stryker's JSON report and compares per-scenario verdicts with expected.json.
import { readFileSync } from 'node:fs';
const report = JSON.parse(readFileSync('reports/mutation/mutation.json', 'utf8'));
const expected = JSON.parse(readFileSync('expected.json', 'utf8'));
let ok = 0;
for (const [name, { want, why }] of Object.entries(expected)) {
  const file = Object.keys(report.files).find((f) => f.includes(name));
  const mutants = report.files[file].mutants;
  const bad = mutants.filter((m) => m.status === 'Survived' || m.status === 'NoCoverage');
  const got = bad.length ? 'block' : 'allow';
  if (got === want) ok++;
  const detail = bad.map((m) => `${m.mutatorName}@L${m.location.start.line}:${m.replacement ?? ''}`).join(', ');
  console.log(`${got === want ? 'PASS' : 'FAIL'}  ${name.padEnd(17)} want=${want} got=${got}  mutants=${mutants.length} bad=${bad.length}  ${detail}  (${why})`);
}
console.log(`\n${ok}/${Object.keys(expected).length} scenarios match`);
