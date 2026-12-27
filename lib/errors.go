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
package lib

import (
	"fmt"

	"github.com/vedadiyan/exql/lang"
)

// ArgumentError returns the error for a wrong number of arguments.
func ArgumentError(name string, expected int) error {
	return fmt.Errorf("%s: expected %d arguments", name, expected)
}

// ContextError returns the error for a first argument that is not a map.
func ContextError(name string, value lang.Value) error {
	return fmt.Errorf("%s: first argument must be map, got %T", name, value)
}

// StringError returns the error for a value that is not a text.
func StringError(name string, value lang.Value) error {
	return fmt.Errorf("%s: expected string, got %T", name, value)
}

// ListError returns the error for a value that is not a list.
func ListError(name string, value lang.Value) error {
	return fmt.Errorf("%s: expected list, got %T", name, value)
}

// MapError returns the error for a value that is not a map.
func MapError(name string, value lang.Value) error {
	return fmt.Errorf("%s: expected map, got %T", name, value)
}

// RangeError returns the error for a number of arguments outside a range.
func RangeError(name string, min, max int) error {
	return fmt.Errorf("%s: expected %d to %d arguments", name, min, max)
}

// ArgumentErrorMin returns the error for too few arguments.
func ArgumentErrorMin(name string, expected int) error {
	return fmt.Errorf("%s: expected at least %d argument(s)", name, expected)
}

// ArgumentErrorRange returns the error for a number of arguments that is neither min nor max.
func ArgumentErrorRange(name string, min, max int) error {
	return fmt.Errorf("%s: expected %d or %d arguments", name, min, max)
}

// RgumentErrorMultiRange returns the same error as ArgumentErrorMultiRange. It is kept for existing callers.
func RgumentErrorMultiRange(name string, expected []int) error {
	return fmt.Errorf("%s: expected %v arguments", name, expected)
}

// ArgumentErrorMultiRange returns the error for a number of arguments that is not in a list.
func ArgumentErrorMultiRange(name string, expected []int) error {
	return fmt.Errorf("%s: expected %v arguments", name, expected)
}

// ArgumenErrorType returns the error for an argument of the wrong type.
func ArgumenErrorType(name string, pos int, value string, actualValue any) error {
	v := "rd"
	switch pos {
	case 1:
		{
			v = "st"
		}
	case 2:
		{
			v = "nd"
		}
	}
	return fmt.Errorf("%s: %d%s argument must be %s, got %T", name, pos, v, value, actualValue)
}
