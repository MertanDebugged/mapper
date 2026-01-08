package mapper_test

import (
	"github.com/MertanDebugged/mapper"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMapper_Into_Success(t *testing.T) {
	type NestedType struct {
		Simple string
		Ptr    *NestedType
	}

	type assignable int

	type InputType struct {
		Simple      string
		Slice       []string
		Nested      NestedType
		Assignable  assignable
		Convertible float64

		Unshared       int
		UnsharedNested NestedType
		unexported     string
	}

	type OutputType struct {
		Simple      string
		Slice       []string
		Nested      NestedType
		Assignable  int
		Convertible int32

		Extra       string
		ExtraNested NestedType
	}

	input := InputType{
		Simple: "simple",
		Slice:  []string{"one", "two", "three"},
		Nested: NestedType{
			Simple: "simple_nested",
			Ptr:    &NestedType{Simple: "simple_nested_ptr"},
		},
		Assignable:  assignable(42),
		Convertible: 3.14,
		Unshared:    42,
		UnsharedNested: NestedType{
			Simple: "unshared_nested",
			Ptr:    &NestedType{Simple: "unshared_nested_ptr"},
		},
		unexported: "unexported",
	}

	expected := OutputType{
		Simple: "simple",
		Slice:  []string{"one", "two", "three"},
		Nested: NestedType{
			Simple: "simple_nested",
			Ptr:    input.Nested.Ptr,
		},
		Assignable:  42,
		Convertible: 3,
		Extra:       "",
		ExtraNested: NestedType{},
	}

	// Default mapping function
	result := mapper.Into[OutputType](input)
	require.Equal(t, expected, result)
}

func TestMapper_Into_NilInput(t *testing.T) {
	type InputType struct {
		Simple string
	}

	type OutputType struct {
		Simple string
	}

	var input *InputType = nil

	expected := OutputType{}

	// Default mapping function
	result := mapper.Into[OutputType](input)
	require.Equal(t, expected, result)
}

func TestMapper_Into_SliceInput(t *testing.T) {
	type InputType struct {
		Simple string
	}

	type OutputType struct {
		Simple string
	}

	input := []InputType{
		{Simple: "one"},
		{Simple: "two"},
		{Simple: "three"},
	}

	expected := []OutputType{
		{Simple: "one"},
		{Simple: "two"},
		{Simple: "three"},
	}

	// Default mapping function
	result := mapper.Into[[]OutputType](input)
	require.Equal(t, expected, result)
}

func TestMapper_Into_DifferentKind(t *testing.T) {
	type InputType struct {
		Simple string
	}

	type OutputType struct {
		Slice []string
	}

	input := InputType{
		Simple: "simple",
	}

	expected := OutputType{}

	// Default mapping function
	result := mapper.Into[OutputType](input)
	require.Equal(t, expected, result)
}
