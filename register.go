package mapper

import (
	"reflect"
	"sync"
)

var mappings = make(map[reflect.Type]map[reflect.Type]func(any) any)
var mutex sync.RWMutex

func Register[In any, Out any](fn func(input In) Out) {
	inputType := reflect.TypeOf(*new(In))
	outputType := reflect.TypeOf(*new(Out))

	mutex.Lock()
	defer mutex.Unlock()

	if _, ok := mappings[inputType]; !ok {
		mappings[inputType] = make(map[reflect.Type]func(any) any)
	}

	mappings[inputType][outputType] = func(input any) any {
		return fn(input.(In))
	}
}
