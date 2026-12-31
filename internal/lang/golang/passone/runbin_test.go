package main

import "time"

// runBin is runBinTo with a wall limit only.
func runBin(dir string, limit time.Duration, env []string, bin string, args ...string) outcome {
	return runBinCPU(dir, limit, 0, env, bin, args...)
}

// runBinCPU is runBin with a CPU limit as well (#1047).
func runBinCPU(dir string, limit, cpu time.Duration, env []string, bin string, args ...string) outcome {
	o, _ := runBinUsed(dir, limit, cpu, env, bin, args...)
	return o
}

// runBinUsed is runBinCPU with the CPU time of the run as well (#1499).
func runBinUsed(dir string, limit, cpu time.Duration, env []string, bin string, args ...string) (o outcome, used time.Duration) {
	return runBinIdle(dir, limit, 0, cpu, nil, env, bin, args...)
}

// runBinIdle is runBinUsed with the idle cut (#1918).
func runBinIdle(dir string, limit, idleAt, cpu time.Duration, reading func(pid int) (time.Duration, bool), env []string, bin string, args ...string) (o outcome, used time.Duration) {
	return runBinTo(nil, dir, limit, idleAt, cpu, reading, env, bin, args...)
}
