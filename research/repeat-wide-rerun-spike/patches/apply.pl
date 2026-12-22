#!/usr/bin/perl
# SPIKE #1633: applies the prototype of "R" to the scratch clone it runs in
# (cwd), inside the container. Each replacement must match exactly once.
use strict;
use warnings;

sub rep {
	my ($file, $old, $new) = @_;
	local $/;
	open(my $in, '<', $file) or die "$file: $!";
	my $s = <$in>;
	close($in);
	chomp($old);
	chomp($new);
	my $i = index($s, $old);
	die "$file: no match for:\n$old\n" if $i < 0;
	die "$file: two matches for:\n$old\n" if index($s, $old, $i + 1) >= 0;
	substr($s, $i, length($old)) = $new;
	open(my $out, '>', $file) or die "$file: $!";
	print $out $s;
	close($out);
}

sub copy {
	my ($from, $to) = @_;
	system('cp', $from, $to) == 0 or die "cp $from $to";
}

copy('/s/patches/covcache_proven.go.txt', 'internal/covcache/proven.go');
copy('/s/patches/result_proven.go.txt', 'internal/result/proven.go');
copy('/s/patches/check_spike1633_test.go.txt', 'internal/check/spike1633_test.go');
copy('/s/patches/runner_spike1633.go.txt', 'internal/runner/spike1633.go');
copy('/s/patches/check_spike1633_matrix_test.go.txt', 'internal/check/spike1633_matrix_test.go');

# AfterGreen: the choice, and the proven map after a complete run.
rep('internal/result/aftergreen.go', <<'OLD', <<'NEW');
	units := affectedUnits(vcs, l, c, root, shadow)
	_, ran, timedOut, failed := runner.CoverageRun(vcs, l, c, root, files, units, units == nil)
OLD
	ch := chosen(vcs, l, c, root, shadow) // SPIKE #1633
	units := ch.units
	m, ran, timedOut, failed := runner.CoverageRun(vcs, l, c, root, files, units, units == nil)
NEW

rep('internal/result/aftergreen.go', <<'OLD', <<'NEW');
		var results map[lang.UnitID]bool
		r, cause, results, problem = settle(vcs, l, c, root, files, shadow, ran)
		s.Units = results
OLD
		var results map[lang.UnitID]bool
		ch.prove(l, c, root, m, ran) // SPIKE #1633
		r, cause, results, problem = settle(vcs, l, c, root, files, shadow, ran)
		s.Units = results
NEW

# stateTouching: the choice for the affected run of a production edit on
# red; the before-state keeps the last green's unless TODD_SPIKE_R=before.
rep('internal/result/result.go', <<'OLD', <<'NEW');
	units := affectedUnits(vcs, l, c, root, shadow)
	switch {
OLD
	var ch choice // SPIKE #1633
	if affected || strings.Contains(os.Getenv("TODD_SPIKE_R"), "before") {
		ch = chosen(vcs, l, c, root, shadow)
	} else {
		ch.units = affectedUnits(vcs, l, c, root, shadow)
	}
	units := ch.units
	switch {
NEW

rep('internal/result/result.go', <<'OLD', <<'NEW');
		r, cause, results, problem = coverageResult(vcs, l, c, root, files, shadow, units)
		if r, cause, counting = count(r, cause, results); counting != "" {
OLD
		r, cause, results, problem = coverageResultOf(vcs, l, c, root, files, shadow, ch)
		if r, cause, counting = count(r, cause, results); counting != "" {
NEW

rep('internal/result/result.go', <<'OLD', <<'NEW');
	_, ran, timedOut, problem := runner.CoverageRun(vcs, l, c, root, files, units, units == nil)
	switch {
	case timedOut:
		return lang.Amber, "timeout", nil, ""
OLD
	return coverageResultOf(vcs, l, c, root, files, shadow, choice{units: units})
}

// coverageResultOf is coverageResult of a choice, which a complete run
// proves (SPIKE #1633).
func coverageResultOf(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, shadow string, ch choice) (r lang.Result, cause string, results map[lang.UnitID]bool, problem string) {
	units := ch.units
	m, ran, timedOut, problem := runner.CoverageRun(vcs, l, c, root, files, units, units == nil)
	switch {
	case timedOut:
		return lang.Amber, "timeout", nil, ""
NEW

rep('internal/result/result.go', <<'OLD', <<'NEW');
		return r, cause, results, problem
	}
	return settle(vcs, l, c, root, files, shadow, ran)
}
OLD
		return r, cause, results, problem
	}
	ch.prove(l, c, root, m, ran)
	return settle(vcs, l, c, root, files, shadow, ran)
}
NEW

rep('internal/result/result.go', <<'OLD', <<'NEW');
	"slices"

	"github.com/s0enke/todd/internal/base"
OLD
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/base"
NEW

# R2 (only with r2 in TODD_SPIKE_R): the map refresh reads a proven map too.
rep('internal/runner/run.go', <<'OLD', <<'NEW');
	only := append([]lang.Unit(nil), units...) // never the caller's array
	// The stale entries by cause, for the coverage map line (#1015).
OLD
	only := append([]lang.Unit(nil), units...) // never the caller's array
	cached = spikeBase(vcs, l, c, root, files, shadow, cached, now)
	// The stale entries by cause, for the coverage map line (#1015).
NEW

# r3 (only with r3 in TODD_SPIKE_R): the gated refresh, from the values the
# run has anyway.
rep('internal/runner/run.go', <<'OLD', <<'NEW');
		stale, by, every := covcache.StaleWith(cached, now, shadow, Standing(vcs, l, c, root, files), Conversions(vcs, l, c, root, files)) // an unseen file through standing lines (#920)
OLD
		standing, conversions := Standing(vcs, l, c, root, files), Conversions(vcs, l, c, root, files)
		stale, by, every := covcache.StaleWith(cached, now, shadow, standing, conversions) // an unseen file through standing lines (#920)
		cached, stale, by, every = spikeGate(c, root, shadow, cached, now, standing, conversions, stale, by, every)
NEW

print "applied\n";
