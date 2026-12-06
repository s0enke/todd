package s

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type S struct{ suite.Suite }

func (s *S) TestA() {}

func TestSuite(t *testing.T) { suite.Run(t, new(S)) }
