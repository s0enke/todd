package p

func Price(net int) int { return gross(net) }

func Fee(net int) int { return 2 * gross(net) }

func gross(n int) int { return n + n*19/100 }
