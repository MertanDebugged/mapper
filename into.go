package mapper

import (
	"fmt"
	"reflect"
)

// Into maps input to output type using a registered mapping function.
// If no mapping function is registered, it performs a default map.
func Into[Out any, In any](input In) Out {
	var output Out

	// Determine input and output types.
	inputType := reflect.TypeOf(input)
	outputType := reflect.TypeOf(output)

	// Try a registered mapper first.
	mutex.RLock()
	mapper, ok := mappings[inputType][outputType]
	mutex.RUnlock()

	// Use the registered mapper if available.
	if ok {
		return mapper(input).(Out)
	}

	// Fallback to default mapping.
	return defaultMap[In, Out](input)
}

// defaultMap performs a field-by-field copy from input to output for matching fields.
func defaultMap[In any, Out any](input In) Out {
	var output Out

	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("panic: %v\n", r)
			output = *new(Out)
		}
	}()

	// Get reflect values.
	inVal := reflect.ValueOf(input)
	outVal := reflect.ValueOf(&output).Elem()

	// Return zero when input is a nil pointer.
	if inVal.Kind() == reflect.Ptr && inVal.IsNil() {
		return output
	}

	// Return zero when kinds do not match.
	if inVal.Kind() != outVal.Kind() {
		return output
	}

	// Map slices element-by-element.
	if inVal.Kind() == reflect.Slice {
		mapSlice(inVal, outVal)
		return output
	}

	// Map structs field-by-field.
	copyStructFields(inVal, outVal)
	return output
}

// mapSlice maps elements from the input slice into the output slice.
func mapSlice(inVal, outVal reflect.Value) {
	// Compute slice length.
	sliceLen := inVal.Len()

	// Handle empty slice quickly.
	if sliceLen == 0 {
		emptySlice := reflect.MakeSlice(outVal.Type(), 0, 0)
		outVal.Set(emptySlice)
		return
	}

	// Allocate destination slice with equal length and capacity.
	newSlice := reflect.MakeSlice(outVal.Type(), sliceLen, sliceLen)

	// Get element types for registered mappers.
	inItemType := reflect.TypeOf(inVal.Index(0).Interface())
	outItemType := reflect.TypeOf(newSlice.Index(0).Interface())

	// Map each element into the destination slice.
	for i := 0; i < sliceLen; i++ {
		inItemVal := inVal.Index(i)
		mapped := mapSliceElement(inItemVal, inItemType, outItemType)
		newSlice.Index(i).Set(mapped)
	}

	// Store the newly built slice.
	outVal.Set(newSlice)
}

// mapSliceElement maps a single slice element to the destination element type.
func mapSliceElement(inItemVal reflect.Value, inItemType, outItemType reflect.Type) reflect.Value {
	// Try a registered mapper for element types.
	mutex.RLock()
	mapper, ok := mappings[inItemType][outItemType]
	mutex.RUnlock()
	if ok {
		mv := reflect.ValueOf(mapper(inItemVal.Interface()))
		// Use the mapped value when types are compatible.
		if mv.IsValid() {
			if mv.Type().AssignableTo(outItemType) {
				return mv
			}
			if mv.Type().ConvertibleTo(outItemType) {
				return mv.Convert(outItemType)
			}
		}
		// Fall through if incompatible output.
	}

	// Assign directly when types are assignable.
	if inItemVal.Type().AssignableTo(outItemType) {
		if inItemVal.Type() == outItemType {
			return inItemVal
		}
		return inItemVal.Convert(outItemType)
	}

	// Convert directly when possible.
	if inItemVal.Type().ConvertibleTo(outItemType) {
		return inItemVal.Convert(outItemType)
	}

	// Copy fields when both sides are structs.
	if inItemVal.Kind() == reflect.Struct && outItemType.Kind() == reflect.Struct {
		outItemVal := reflect.New(outItemType).Elem()
		copyStructFields(inItemVal, outItemVal)
		return outItemVal
	}

	// Fallback to zero value if nothing matches.
	return reflect.Zero(outItemType)
}

// copyStructFields copies exported fields by name using equal/assignable/convertible rules.
func copyStructFields(inVal, outVal reflect.Value) {
	// Iterate over input fields.
	for i := 0; i < inVal.NumField(); i++ {
		f := inVal.Type().Field(i)

		// Skip unexported fields.
		if f.PkgPath != "" {
			continue
		}

		// Find destination field by name.
		outFieldVal := outVal.FieldByName(f.Name)
		if !outFieldVal.IsValid() || !outFieldVal.CanSet() {
			continue
		}

		// Access source field value.
		inFieldVal := inVal.Field(i)

		// Set directly when types match.
		if inFieldVal.Type() == outFieldVal.Type() {
			outFieldVal.Set(inFieldVal)
			continue
		}

		// Set via assignment when assignable.
		if inFieldVal.Type().AssignableTo(outFieldVal.Type()) {
			outFieldVal.Set(inFieldVal.Convert(outFieldVal.Type()))
			continue
		}

		// Set via conversion when convertible.
		if inFieldVal.Type().ConvertibleTo(outFieldVal.Type()) {
			outFieldVal.Set(inFieldVal.Convert(outFieldVal.Type()))
			continue
		}
	}
}
