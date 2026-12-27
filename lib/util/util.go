/*
 * Copyright 2025 Pouya Vedadiyan
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

// Package util provides the functions of the library util.
package util

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/vedadiyan/exql/lang"
	"github.com/vedadiyan/exql/lib"
)

// Conditional Functions

// conditionalIf returns the function util.if.
// Returns a value based on a condition (ternary operator).
func conditionalIf() (string, lang.Function) {
	name := "if"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) < 2 || len(args) > 3 {
			return nil, lib.RangeError(name, 2, 3)
		}

		condition, err := lib.ToBool(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: condition argument: %w", name, err)
		}

		if condition {
			return args[1], nil
		}

		if len(args) == 3 {
			return args[2], nil
		}

		return nil, nil
	}
	return name, fn
}

// conditionalUnless returns the function util.unless.
// Opposite of if - returns a value when condition is false.

// conditionalUnless returns the function util.unless.
// Opposite of if - returns a value when condition is false.
func conditionalUnless() (string, lang.Function) {
	name := "unless"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) < 2 || len(args) > 3 {
			return nil, lib.RangeError(name, 2, 3)
		}

		condition, err := lib.ToBool(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: condition argument: %w", name, err)
		}

		if !condition {
			return args[1], nil
		}

		if len(args) == 3 {
			return args[2], nil
		}

		return nil, nil
	}
	return name, fn
}

// conditionalSwitch returns the function util.switch.
// Multi-way conditional based on value matching.

// conditionalSwitch returns the function util.switch.
// Multi-way conditional based on value matching.
func conditionalSwitch() (string, lang.Function) {
	name := "switch"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) < 3 || (len(args)-1)%2 == 0 {
			return nil, fmt.Errorf("%s: expected an odd number of arguments (value, case1, result1, ... , default)", name)
		}

		testValue := args[0]

		// Check each case pair
		for i := 1; i < len(args)-1; i += 2 {
			caseValue := args[i]
			result := args[i+1]

			if deepEqual(testValue, caseValue) {
				return result, nil
			}
		}

		// Return default value (last argument)
		return args[len(args)-1], nil
	}
	return name, fn
}

// Null Coalescing Functions

// coalesce returns the function util.coalesce.
// Returns the first non-null value from a list.
func coalesce() (string, lang.Function) {
	name := "coalesce"
	fn := func(args []lang.Value) (lang.Value, error) {
		for _, arg := range args {
			if arg != nil && !isNull(arg) {
				return arg, nil
			}
		}
		return nil, nil
	}
	return name, fn
}

// defaultValue returns the function util.default.
// Returns a default value if the first value is null.

// defaultValue returns the function util.default.
// Returns a default value if the first value is null.
func defaultValue() (string, lang.Function) {
	name := "default"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 2 {
			return nil, lib.ArgumentError(name, 2)
		}

		value := args[0]
		defaultVal := args[1]

		if value == nil || isNull(value) {
			return defaultVal, nil
		}

		return value, nil
	}
	return name, fn
}

// firstNonNull returns the function util.firstNonNull.
// Alias for coalesce() - returns first non-null value.

// firstNonNull returns the function util.firstNonNull.
// Alias for coalesce() - returns first non-null value.
func firstNonNull() (string, lang.Function) {
	name := "firstNonNull"
	_, coalesceFunc := coalesce()
	fn := func(args []lang.Value) (lang.Value, error) {
		return coalesceFunc(args)
	}
	return name, fn
}

// firstNonEmpty returns the function util.firstNonEmpty.
// Returns the first non-empty value (not null and not empty string/collection).

// firstNonEmpty returns the function util.firstNonEmpty.
// Returns the first non-empty value (not null and not empty string/collection).
func firstNonEmpty() (string, lang.Function) {
	name := "firstNonEmpty"
	fn := func(args []lang.Value) (lang.Value, error) {
		for _, arg := range args {
			if arg != nil && !isEmpty(arg) {
				return arg, nil
			}
		}
		return nil, nil
	}
	return name, fn
}

// Comparison and Selection

// greatest returns the function util.greatest.
// Returns the largest value from the arguments.
func greatest() (string, lang.Function) {
	name := "greatest"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) == 0 {
			return nil, nil
		}

		max := args[0]
		for i := 1; i < len(args); i++ {
			comparison, err := compare(args[i], max)
			if err != nil {
				return nil, fmt.Errorf("%s: comparison failed: %w", name, err)
			}
			if comparison > 0 {
				max = args[i]
			}
		}
		return max, nil
	}
	return name, fn
}

// least returns the function util.least.
// Returns the smallest value from the arguments.

// least returns the function util.least.
// Returns the smallest value from the arguments.
func least() (string, lang.Function) {
	name := "least"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) == 0 {
			return nil, nil
		}

		min := args[0]
		for i := 1; i < len(args); i++ {
			comparison, err := compare(args[i], min)
			if err != nil {
				return nil, fmt.Errorf("%s: comparison failed: %w", name, err)
			}
			if comparison < 0 {
				min = args[i]
			}
		}
		return min, nil
	}
	return name, fn
}

// choose returns the function util.choose.
// Selects a value by 1-based index from options.

// choose returns the function util.choose.
// Selects a value by 1-based index from options.
func choose() (string, lang.Function) {
	name := "choose"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) < 2 {
			return nil, fmt.Errorf("%s: expected at least 2 arguments", name)
		}

		index, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: index argument: %w", name, err)
		}

		intIndex := int(index)
		if intIndex < 1 || intIndex > len(args)-1 {
			return nil, fmt.Errorf("%s: index out of bounds", name)
		}

		return args[intIndex], nil // 1-based indexing
	}
	return name, fn
}

// Debugging and Inspection

// debugPrint returns the function util.debug.
// Prints debug information to console and returns first value.
func debugPrint() (string, lang.Function) {
	name := "debug"
	fn := func(args []lang.Value) (lang.Value, error) {
		var parts []string
		for _, arg := range args {
			parts = append(parts, formatValueForDebug(arg))
		}

		message := strings.Join(parts, " ")
		fmt.Println("[DEBUG]", message)

		// Return the first argument (or nil if no args)
		if len(args) > 0 {
			return args[0], nil
		}
		return nil, nil
	}
	return name, fn
}

// inspect returns the function util.inspect.
// Returns a detailed string description of a value's type and content.

// inspect returns the function util.inspect.
// Returns a detailed string description of a value's type and content.
func inspect() (string, lang.Function) {
	name := "inspect"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}

		return lang.StringValue(formatValueForInspect(args[0])), nil
	}
	return name, fn
}

// dump returns the function util.dump.
// Returns detailed string descriptions of multiple values, separated by newlines.

// dump returns the function util.dump.
// Returns detailed string descriptions of multiple values, separated by newlines.
func dump() (string, lang.Function) {
	name := "dump"
	fn := func(args []lang.Value) (lang.Value, error) {
		var parts []string
		for _, arg := range args {
			parts = append(parts, formatValueForInspect(arg))
		}

		return lang.StringValue(strings.Join(parts, "\n")), nil
	}
	return name, fn
}

// Identity and Pass-through

// identity returns the function util.identity.
// Returns the input value unchanged (identity function).
func identity() (string, lang.Function) {
	name := "identity"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		return args[0], nil
	}
	return name, fn
}

// noop returns the function util.noop.
// No-operation function that ignores all arguments.

// noop returns the function util.noop.
// No-operation function that ignores all arguments.
func noop() (string, lang.Function) {
	name := "noop"
	fn := func(args []lang.Value) (lang.Value, error) {
		return nil, nil
	}
	return name, fn
}

// constant returns the function util.constant.
// Returns the input value (alias for identity).

// constant returns the function util.constant.
// Returns the input value (alias for identity).
func constant() (string, lang.Function) {
	name := "constant"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		return args[0], nil
	}
	return name, fn
}

// Error Handling

// tryOr returns the function util.tryOr.
// Returns value if not null, otherwise returns fallback.
func tryOr() (string, lang.Function) {
	name := "tryOr"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 2 {
			return nil, lib.ArgumentError(name, 2)
		}

		value := args[0]
		fallback := args[1]

		if value == nil {
			return fallback, nil
		}

		return value, nil
	}
	return name, fn
}

// safe returns the function util.safe.
// Returns value if not null, otherwise returns null (null-safe wrapper).

// safe returns the function util.safe.
// Returns value if not null, otherwise returns null (null-safe wrapper).
func safe() (string, lang.Function) {
	name := "safe"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}

		value := args[0]
		if value == nil {
			return nil, nil
		}

		return value, nil
	}
	return name, fn
}

// Type Conversion Utilities

// toString returns the function util.tostring.
// Converts a value to its string representation.
func toString() (string, lang.Function) {
	name := "tostring"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		val, err := lib.ToString(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return val, nil
	}
	return name, fn
}

// toNumber returns the function util.tonumber.
// Converts a value to a number.

// toNumber returns the function util.tonumber.
// Converts a value to a number.
func toNumber() (string, lang.Function) {
	name := "tonumber"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		val, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return lang.NumberValue(val), nil
	}
	return name, fn
}

// toBool returns the function util.tobool.
// Converts a value to a boolean.

// toBool returns the function util.tobool.
// Converts a value to a boolean.
func toBool() (string, lang.Function) {
	name := "tobool"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		val, err := lib.ToBool(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return lang.BoolValue(val), nil
	}
	return name, fn
}

// toList returns the function util.tolist.
// Converts arguments to a list.

// toList returns the function util.tolist.
// Converts arguments to a list.
func toList() (string, lang.Function) {
	name := "tolist"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) == 0 {
			return lang.ListValue{}, nil
		}

		if len(args) == 1 {
			if list, ok := args[0].(lang.ListValue); ok {
				return list, nil
			}
			return lang.ListValue{args[0]}, nil
		}

		result := make(lang.ListValue, len(args))
		copy(result, args)
		return result, nil
	}
	return name, fn
}

// Validation Utilities

// assert returns the function util.assert.
// Throws an error if condition is false.
func assert() (string, lang.Function) {
	name := "assert"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) < 1 || len(args) > 2 {
			return nil, lib.RangeError(name, 1, 2)
		}

		condition, err := lib.ToBool(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: condition argument: %w", name, err)
		}

		if !condition {
			message := "Assertion failed"
			if len(args) == 2 {
				msg, err := lib.ToString(args[1])
				if err != nil {
					return nil, fmt.Errorf("%s: message argument: %w", name, err)
				}
				message = string(msg)
			}
			return nil, fmt.Errorf("assertion failed: %s", message)
		}

		return lang.BoolValue(true), nil
	}
	return name, fn
}

// validate returns the function util.validate.
// Returns value if condition is true, otherwise returns fallback.

// validate returns the function util.validate.
// Returns value if condition is true, otherwise returns fallback.
func validate() (string, lang.Function) {
	name := "validate"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) < 2 || len(args) > 3 {
			return nil, lib.RangeError(name, 2, 3)
		}

		value := args[0]
		condition, err := lib.ToBool(args[1])
		if err != nil {
			return nil, fmt.Errorf("%s: condition argument: %w", name, err)
		}

		if condition {
			return value, nil
		}

		if len(args) == 3 {
			return args[2], nil // Return fallback
		}

		return nil, nil
	}
	return name, fn
}

// require returns the function util.require.
// Throws an error if value is null or undefined.

// require returns the function util.require.
// Throws an error if value is null or undefined.
func require() (string, lang.Function) {
	name := "require"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) < 1 || len(args) > 2 {
			return nil, lib.RangeError(name, 1, 2)
		}

		value := args[0]
		if value == nil || isNull(value) {
			message := "Required value is null"
			if len(args) == 2 {
				msg, err := lib.ToString(args[1])
				if err != nil {
					return nil, fmt.Errorf("%s: message argument: %w", name, err)
				}
				message = string(msg)
			}
			return nil, fmt.Errorf("required value missing: %s", message)
		}

		return value, nil
	}
	return name, fn
}

// Functional Utilities

// apply returns the function util.apply.
// Identity function for function application patterns.
func apply() (string, lang.Function) {
	name := "apply"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) < 1 {
			return nil, fmt.Errorf("%s: expected at least 1 argument", name)
		}
		return args[0], nil
	}
	return name, fn
}

// pipe returns the function util.pipe.
// Identity function for piping patterns.

// pipe returns the function util.pipe.
// Identity function for piping patterns.
func pipe() (string, lang.Function) {
	name := "pipe"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) < 1 {
			return nil, fmt.Errorf("%s: expected at least 1 argument", name)
		}
		return args[0], nil
	}
	return name, fn
}

// compose returns the function util.compose.
// Identity function for composition patterns.

// compose returns the function util.compose.
// Identity function for composition patterns.
func compose() (string, lang.Function) {
	name := "compose"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) < 1 {
			return nil, fmt.Errorf("%s: expected at least 1 argument", name)
		}
		return args[0], nil
	}
	return name, fn
}

// Miscellaneous Utilities

// uuid_ returns the function util.uuid.
// Generates a new UUID (Universally Unique Identifier).
func uuid_() (string, lang.Function) {
	name := "uuid"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 0 {
			return nil, lib.ArgumentError(name, 0)
		}
		return lang.StringValue(uuid.NewString()), nil
	}
	return name, fn
}

// timestamp returns the function util.timestamp.
// Returns the current Unix timestamp in seconds.

// timestamp returns the function util.timestamp.
// Returns the current Unix timestamp in seconds.
func timestamp() (string, lang.Function) {
	name := "timestamp"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 0 {
			return nil, lib.ArgumentError(name, 0)
		}
		return lang.NumberValue(float64(time.Now().Unix())), nil
	}
	return name, fn
}

// randomString returns the function util.randomString.
// Generates a random alphanumeric string.

// randomString returns the function util.randomString.
// Generates a random alphanumeric string.
func randomString() (string, lang.Function) {
	name := "randomString"
	fn := func(args []lang.Value) (lang.Value, error) {
		length := 10 // default length
		if len(args) == 1 {
			l, err := lib.ToNumber(args[0])
			if err != nil {
				return nil, fmt.Errorf("%s: length argument: %w", name, err)
			}
			length = int(l)
			if length <= 0 {
				length = 10
			}
			if length > 1000 {
				length = 1000 // cap at 1000 chars
			}
		} else if len(args) != 0 {
			return nil, lib.RangeError(name, 0, 1)
		}

		chars := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
		result := make([]byte, length)
		rand.Seed(time.Now().UnixNano())
		for i := range result {
			result[i] = chars[rand.Intn(len(chars))]
		}

		return lang.StringValue(string(result)), nil
	}
	return name, fn
}

// memoize returns the function util.memoize.
// Placeholder for memoization (currently returns input unchanged).

// memoize returns the function util.memoize.
// Placeholder for memoization (currently returns input unchanged).
func memoize() (string, lang.Function) {
	name := "memoize"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) < 1 {
			return nil, fmt.Errorf("%s: expected at least 1 argument", name)
		}
		return args[0], nil
	}
	return name, fn
}

// benchmark returns the function util.benchmark.
// Placeholder for benchmarking (returns mock timing).

// benchmark returns the function util.benchmark.
// Placeholder for benchmarking (returns mock timing).
func benchmark() (string, lang.Function) {
	name := "benchmark"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) < 1 {
			return nil, fmt.Errorf("%s: expected at least 1 argument", name)
		}
		return lang.NumberValue(0.001), nil
	}
	return name, fn
}

// Helper functions for utility operations
func isNull(v lang.Value) bool {
	return v == nil
}

// isEmpty returns whether a value is null or has no content.
func isEmpty(v lang.Value) bool {
	if v == nil {
		return true
	}

	switch val := v.(type) {
	case lang.StringValue:
		return strings.TrimSpace(string(val)) == ""
	case lang.ListValue:
		return len(val) == 0
	case lang.MapValue:
		return len(val) == 0
	default:
		return isNull(v)
	}
}

// compare returns -1, 0 or 1 for the order of two values.
func compare(a, b lang.Value) (int, error) {
	aNum, err := lib.ToNumber(a)
	if err != nil {
		return 0, fmt.Errorf("failed to convert first argument to number: %w", err)
	}
	bNum, err := lib.ToNumber(b)
	if err != nil {
		return 0, fmt.Errorf("failed to convert second argument to number: %w", err)
	}

	if aNum < bNum {
		return -1, nil
	}
	if aNum > bNum {
		return 1, nil
	}
	return 0, nil
}

// deepEqual returns whether two values are equal, including everything in them.
func deepEqual(a, b lang.Value) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}

	return formatValueForDebug(a) == formatValueForDebug(b)
}

// formatValueForDebug returns a value as text with its type.
func formatValueForDebug(v lang.Value) string {
	if v == nil {
		return "null"
	}

	switch val := v.(type) {
	case lang.BoolValue:
		if bool(val) {
			return "true"
		}
		return "false"
	case lang.NumberValue:
		return strconv.FormatFloat(float64(val), 'g', -1, 64)
	case lang.StringValue:
		return fmt.Sprintf("\"%s\"", string(val))
	case lang.ListValue:
		var items []string
		for _, item := range val {
			items = append(items, formatValueForDebug(item))
		}
		return "[" + strings.Join(items, ", ") + "]"
	case lang.MapValue:
		var pairs []string
		for k, v := range val {
			pairs = append(pairs, fmt.Sprintf("\"%s\": %s", k, formatValueForDebug(v)))
		}
		return "{" + strings.Join(pairs, ", ") + "}"
	default:
		return "unknown"
	}
}

// formatValueForInspect returns a value as text with its type and structure.
func formatValueForInspect(v lang.Value) string {
	if v == nil {
		return "null"
	}

	switch val := v.(type) {
	case lang.BoolValue:
		return fmt.Sprintf("boolean: %v", bool(val))
	case lang.NumberValue:
		return fmt.Sprintf("number: %g", float64(val))
	case lang.StringValue:
		return fmt.Sprintf("string: \"%s\" (length: %d)", string(val), len(string(val)))
	case lang.ListValue:
		return fmt.Sprintf("list: length %d, elements: %s", len(val), formatValueForDebug(v))
	case lang.MapValue:
		return fmt.Sprintf("map: %d keys, content: %s", len(val), formatValueForDebug(v))
	default:
		return "unknown type"
	}
}

// utilityFunctions lists the functions of this library.
var utilityFunctions = []func() (string, lang.Function){
	conditionalIf,
	conditionalUnless,
	conditionalSwitch,
	coalesce,
	defaultValue,
	firstNonNull,
	firstNonEmpty,
	greatest,
	least,
	choose,
	debugPrint,
	inspect,
	dump,
	identity,
	noop,
	constant,
	tryOr,
	safe,
	toString,
	toNumber,
	toBool,
	toList,
	assert,
	validate,
	require,
	apply,
	pipe,
	compose,
	uuid_,
	timestamp,
	randomString,
	memoize,
	benchmark,
}

// Export returns the functions of this library by their names.
func Export() map[string]lang.Function {
	out := make(map[string]lang.Function)
	for _, value := range utilityFunctions {
		name, fn := value()
		out[name] = fn
	}
	return out
}
