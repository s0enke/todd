package p

func Price(net int) int { return net + net*19/100 }

func Fee(net int) int { return 2 * (net + net*19/100) }
