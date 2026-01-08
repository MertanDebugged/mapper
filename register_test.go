package mapper_test

import (
	"github.com/MertanDebugged/mapper"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMapper_Register(t *testing.T) {
	type InputType struct {
		Simple string
	}

	type OutputType struct {
		Other int
	}

	input := InputType{
		Simple: "123",
	}

	expected := OutputType{
		Other: len(input.Simple),
	}

	// Default mapping function
	mapper.Register[InputType, OutputType](func(in InputType) OutputType {
		return OutputType{
			Other: len(in.Simple),
		}
	})

	result := mapper.Into[OutputType](input)
	require.Equal(t, expected, result)
}
