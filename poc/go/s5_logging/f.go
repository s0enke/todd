package s5_logging

import "log"

func Add(a, b int) int {
	log.Println("adding")
	return a + b
}
