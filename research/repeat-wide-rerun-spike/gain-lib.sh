# SPIKE #1633 gain run: shared by gain-a.sh and gain-b.sh; runs in the
# container. The project is a clone of todd at /s/gain/proj; todd is the
# prototype's binary, run directly (TODD_EXEC empty), state under /s/gain.
export TODD_EXEC=
export TODD_METRICS=/s/gain/metrics.jsonl
export TODD_TEST_TIMEOUT=25m
export TODD_DEADLINE=55m
export XDG_CACHE_HOME=/s/gain/cache
git config --global --add safe.directory '*'
P=/s/gain/proj
TOY=internal/lang/toy/toy.go
MAN=internal/lang/toy/manifest_test.go

# method <value>: toy.go of HEAD with a new method on Toy that returns value.
method() {
	git -C $P show HEAD:$TOY
	printf '\n// Spike1633 is a method the spike adds.\nfunc (Toy) Spike1633() string { return "%s" }\n' "$1"
}

# test <value>: manifest_test.go of HEAD with a test of that method.
newtest() {
	git -C $P show HEAD:$MAN
	printf '\nfunc TestSpike1633(t *testing.T) {\n\tif got := (Toy{}).Spike1633(); got != "%s" {\n\t\tt.Errorf("Spike1633() = %%q, want %s", got)\n\t}\n}\n' "$1" "$1"
}

# step <name> <mode> <file>: a check of file with the content on stdin, as
# the hook asks for one; an allowed edit is written, as the tool would.
step() {
	name=$1; mode=$2; file=$3
	cat > /s/gain/content.tmp
	lines=$(wc -l < $TODD_METRICS 2>/dev/null || echo 0)
	start=$(date +%s)
	(cd $P && TODD_SPIKE_R=$mode /s/gain/todd check $P $file < /s/gain/content.tmp > /s/gain/v-$name.json 2> /s/gain/v-$name.err)
	st=$?
	verdict=$(perl -MJSON::PP -e 'local $/; my $v = decode_json(<STDIN>); print "$v->{verdict} $v->{cause} after=", ($v->{after} // "")' < /s/gain/v-$name.json)
	echo "$name	mode=$mode	exit=$st	secs=$(( $(date +%s) - start ))	metrics_from=$((lines + 1))	$verdict" | tee -a /s/gain/steps.log
	case "$verdict" in allow*) cp /s/gain/content.tmp $P/$file ;; esac
}
