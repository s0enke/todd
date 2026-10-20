#!/bin/sh
# PoC pipeline per production edit on a green tree:
# tests -> same AST (up to local renames) -> only new unused unexported decls -> inline new helpers back -> changed-lines mutation.
M=github.com/jonbaldie/go-mutesting/cmd/go-mutesting@v0.0.0-20260517115904-2b96df113935
git config --global --add safe.directory '*'; git config --global user.email x@y; git config --global user.name x
(cd /t/astsame && go build -o /tmp/astsame .) && (cd /t/newdecls && go build -o /tmp/newdecls .) || exit 1
go run $M --help >/dev/null 2>&1   # warm the tool build
ms() { date +%s%3N; }
for sc in /t/rp/sc/*/; do
  name=$(basename $sc)
  rm -rf /work && cp -r /t/rp/base /work && cd /work && git init -q && git add -A && git commit -qm base
  rm -rf /before && mkdir /before && cp -r /t/rp/base/. /before/
  for step in $(ls $sc | sort -n); do
    cp -r $sc/$step/. /work/; cd /work; git add -A -N
    t0=$(ms); verdict=""; stage=""
    if ! go test ./... >/dev/null 2>&1; then verdict="deny refactor-breaks-tests"; stage=tests; fi
    changed=$(git diff --name-only HEAD | grep '\.go$' | grep -v '_test\.go$')
    # 1 same AST, file by file (only files that existed before)
    if [ -z "$verdict" ]; then
      ok=yes; for f in $changed; do
        if [ -f /before/$f ] && [ -f $f ]; then /tmp/astsame /before/$f $f >/dev/null 2>&1 || ok=no; else ok=no; fi
      done
      [ $ok = yes ] && { verdict="allow refactor"; stage=same-ast; }
    fi
    nd=$(/tmp/newdecls /before /work 2>/dev/null)
    # 2 only new files whose new declarations are unexported and unused
    if [ -z "$verdict" ] && [ -n "$nd" ]; then
      ok=yes; for f in $changed; do [ -f /before/$f ] && ok=no; done
      echo "$nd" | grep -qv " false false$" && ok=no
      [ $ok = yes ] && { verdict="allow refactor"; stage=dead-code; }
    fi
    # 3 inline the new, used helper functions back, delete them, compare
    if [ -z "$verdict" ] && [ -n "$nd" ]; then
      rm -rf /inl && cp -r /work /inl && cd /inl; ok=yes
      for fn in $(echo "$nd" | awk '$3=="true"{print $1}'); do
        def=$(grep -n "^func $fn(" *.go | head -1)
        [ -z "$def" ] && { ok=no; break; }
        dfile=${def%%:*}; dline=$(echo $def | cut -d: -f2); dcol=$(( $(sed -n ${dline}p $dfile | awk -v h="func $fn(" '{print index($0,h)}') + 5 ))
        i=0
        while ref=$(/go/bin/gopls references $dfile:$dline:$dcol 2>/dev/null | head -1) && [ -n "$ref" ] && [ $i -lt 10 ]; do
          rf=${ref%%:*}; rl=$(echo $ref | cut -d: -f2); rc=$(echo $ref | cut -d: -f3 | cut -d- -f1)
          /go/bin/gopls codeaction -kind=refactor.inline.call -exec -write $rf:$rl:$rc >/dev/null 2>&1 || { ok=no; break; }
          i=$((i+1))
          def=$(grep -n "^func $fn(" *.go | head -1); dfile=${def%%:*}; dline=$(echo $def | cut -d: -f2)
        done
        # delete the helper (one-line or block form)
        if sed -n ${dline}p $dfile | grep -q '}$'; then sed -i "${dline}d" $dfile; else sed -i "${dline},/^}/d" $dfile; fi
      done
      if [ $ok = yes ]; then for f in $changed; do
        if [ -f /before/$f ]; then /tmp/astsame /before/$f /inl/$f >/dev/null 2>&1 || ok=no; fi
      done; fi
      cd /work
      [ $ok = yes ] && { verdict="allow refactor"; stage=inline-back; }
    fi
    # 4 changed-lines mutation on the changed production files
    if [ -z "$verdict" ]; then
      files=$(for f in $changed; do [ -f $f ] && echo $f; done)
      if [ -z "$files" ]; then verdict="allow refactor"; stage=deletion-only
      else
        go run $M --git-diff-lines --git-diff-base=HEAD --exec-timeout=10 $files > /tmp/mut.txt 2>&1
        k=$(grep -o '[0-9]* killed' /tmp/mut.txt | cut -d' ' -f1); e=$(grep -o '[0-9]* escaped' /tmp/mut.txt | cut -d' ' -f1)
        # No summary means the tool failed (it prints one even for 0 mutants): fail closed.
        if [ -z "$k" ] || [ -z "$e" ]; then verdict="deny todd-error"; stage="mutation run failed"
        elif [ "$e" -gt 0 ]; then verdict="deny untested-change"; stage="mutation ($k killed, $e escaped)"
        else verdict="allow refactor"; stage="mutation ($k killed)"; fi
      fi
    fi
    printf "%-28s step %s  %-28s %-26s %5sms\n" $name $step "$verdict" "$stage" $(( $(ms) - t0 ))
  done
done
