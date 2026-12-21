package check

// treeListed is testPackaged for the judged tree's tests (#1684) whose listing
// reads the tree it runs in: listed is no test package once calc.toy
// sources a file of it.
type treeListed struct{ testPackaged }

func (k treeListed) DepsCommand() []string {
	exit := "0"
	if k.fail {
		exit = "1"
	}
	return []string{"sh", "-c", `echo deps >> "$1"; grep -q "$2/" calc.toy 2>/dev/null || printf %s "$2"; exit "$3"`, "sh", k.log, k.listed, exit}
}
