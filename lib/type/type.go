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

// Package types provides the functions of the library type.
package types

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/vedadiyan/exql/lang"
	"github.com/vedadiyan/exql/lib"
)

// Basic Type Checking

// typeOf returns the function type.type.
// Returns the type of a value as a string.
func typeOf() (string, lang.Function) {
	name := "type"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		switch args[0].(type) {
		case nil:
			return lang.StringValue("null"), nil
		case lang.BoolValue:
			return lang.StringValue("boolean"), nil
		case lang.NumberValue:
			return lang.StringValue("number"), nil
		case lang.StringValue:
			return lang.StringValue("string"), nil
		case lang.ListValue:
			return lang.StringValue("list"), nil
		case lang.MapValue:
			return lang.StringValue("map"), nil
		default:
			return lang.StringValue("unknown"), nil
		}
	}
	return name, fn
}

// isNull returns the function type.isNull.
// Checks if a value is null.

// isNull returns the function type.isNull.
// Checks if a value is null.
func isNull() (string, lang.Function) {
	name := "isNull"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		return lang.BoolValue(args[0] == nil), nil
	}
	return name, fn
}

// isDefined returns the function type.isDefined.
// Checks if a value is defined (not null).

// isDefined returns the function type.isDefined.
// Checks if a value is defined (not null).
func isDefined() (string, lang.Function) {
	name := "isDefined"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		return lang.BoolValue(args[0] != nil), nil
	}
	return name, fn
}

// isEmpty returns the function type.isEmpty.
// Checks if a value is empty (null, empty string, empty collection, zero, false).

// isEmpty returns the function type.isEmpty.
// Checks if a value is empty (null, empty string, empty collection, zero, false).
func isEmpty() (string, lang.Function) {
	name := "isEmpty"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		switch v := args[0].(type) {
		case nil:
			return lang.BoolValue(true), nil
		case lang.StringValue:
			return lang.BoolValue(string(v) == ""), nil
		case lang.ListValue:
			return lang.BoolValue(len(v) == 0), nil
		case lang.MapValue:
			return lang.BoolValue(len(v) == 0), nil
		case lang.NumberValue:
			return lang.BoolValue(float64(v) == 0), nil
		case lang.BoolValue:
			return lang.BoolValue(!bool(v)), nil
		default:
			return lang.BoolValue(true), nil
		}
	}
	return name, fn
}

// isNotEmpty returns the function type.isNotEmpty.
// Checks if a value is not empty (opposite of isEmpty).

// isNotEmpty returns the function type.isNotEmpty.
// Checks if a value is not empty (opposite of isEmpty).
func isNotEmpty() (string, lang.Function) {
	name := "isNotEmpty"
	_, isEmpty := isEmpty()
	fn := func(args []lang.Value) (lang.Value, error) {
		result, err := isEmpty(args)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if boolVal, ok := result.(lang.BoolValue); ok {
			return lang.BoolValue(!bool(boolVal)), nil
		}
		return nil, fmt.Errorf("%s: unexpected result type", name)
	}
	return name, fn
}

// Primitive Type Checking

// isBool returns the function type.isBool.
// Checks if a value is a boolean.
func isBool() (string, lang.Function) {
	name := "isBool"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		_, ok := args[0].(lang.BoolValue)
		return lang.BoolValue(ok), nil
	}
	return name, fn
}

// isNumber returns the function type.isNumber.
// Checks if a value is a number.

// isNumber returns the function type.isNumber.
// Checks if a value is a number.
func isNumber() (string, lang.Function) {
	name := "isNumber"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		_, ok := args[0].(lang.NumberValue)
		return lang.BoolValue(ok), nil
	}
	return name, fn
}

// isString returns the function type.isString.
// Checks if a value is a string.

// isString returns the function type.isString.
// Checks if a value is a string.
func isString() (string, lang.Function) {
	name := "isString"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		_, ok := args[0].(lang.StringValue)
		return lang.BoolValue(ok), nil
	}
	return name, fn
}

// isList returns the function type.isList.
// Checks if a value is a list/array.

// isList returns the function type.isList.
// Checks if a value is a list/array.
func isList() (string, lang.Function) {
	name := "isList"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		_, ok := args[0].(lang.ListValue)
		return lang.BoolValue(ok), nil
	}
	return name, fn
}

// isMap returns the function type.isMap.
// Checks if a value is a map/object.

// isMap returns the function type.isMap.
// Checks if a value is a map/object.
func isMap() (string, lang.Function) {
	name := "isMap"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		_, ok := args[0].(lang.MapValue)
		return lang.BoolValue(ok), nil
	}
	return name, fn
}

// isArray returns the function type.isArray.
// Alias for isList() - checks if value is an array.

// isArray returns the function type.isArray.
// Alias for isList() - checks if value is an array.
func isArray() (string, lang.Function) {
	name := "isArray"
	_, isList := isList()
	fn := func(args []lang.Value) (lang.Value, error) {
		return isList(args)
	}
	return name, fn
}

// isObject returns the function type.isObject.
// Alias for isMap() - checks if value is an object.

// isObject returns the function type.isObject.
// Alias for isMap() - checks if value is an object.
func isObject() (string, lang.Function) {
	name := "isObject"
	_, isMap := isMap()
	fn := func(args []lang.Value) (lang.Value, error) {
		return isMap(args)
	}
	return name, fn
}

// Number Type Checking

// isInteger returns the function type.isInteger.
// Checks if a value is an integer (whole number).
func isInteger() (string, lang.Function) {
	name := "isInteger"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		if num, ok := args[0].(lang.NumberValue); ok {
			val := float64(num)
			return lang.BoolValue(val == math.Trunc(val) && !math.IsInf(val, 0) && !math.IsNaN(val)), nil
		}
		return lang.BoolValue(false), nil
	}
	return name, fn
}

// isFloat returns the function type.isFloat.
// Checks if a value is a floating-point number.

// isFloat returns the function type.isFloat.
// Checks if a value is a floating-point number.
func isFloat() (string, lang.Function) {
	name := "isFloat"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		if num, ok := args[0].(lang.NumberValue); ok {
			val := float64(num)
			return lang.BoolValue(val != math.Trunc(val) && !math.IsInf(val, 0) && !math.IsNaN(val)), nil
		}
		return lang.BoolValue(false), nil
	}
	return name, fn
}

// isPositive returns the function type.isPositive.
// Checks if a number is positive (> 0).

// isPositive returns the function type.isPositive.
// Checks if a number is positive (> 0).
func isPositive() (string, lang.Function) {
	name := "isPositive"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		if num, ok := args[0].(lang.NumberValue); ok {
			return lang.BoolValue(float64(num) > 0), nil
		}
		return lang.BoolValue(false), nil
	}
	return name, fn
}

// isNegative returns the function type.isNegative.
// Checks if a number is negative (< 0).

// isNegative returns the function type.isNegative.
// Checks if a number is negative (< 0).
func isNegative() (string, lang.Function) {
	name := "isNegative"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		if num, ok := args[0].(lang.NumberValue); ok {
			return lang.BoolValue(float64(num) < 0), nil
		}
		return lang.BoolValue(false), nil
	}
	return name, fn
}

// isZero returns the function type.isZero.
// Checks if a number equals zero.

// isZero returns the function type.isZero.
// Checks if a number equals zero.
func isZero() (string, lang.Function) {
	name := "isZero"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		if num, ok := args[0].(lang.NumberValue); ok {
			return lang.BoolValue(float64(num) == 0), nil
		}
		return lang.BoolValue(false), nil
	}
	return name, fn
}

// isEven returns the function type.isEven.
// Checks if an integer is even.

// isEven returns the function type.isEven.
// Checks if an integer is even.
func isEven() (string, lang.Function) {
	name := "isEven"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		if num, ok := args[0].(lang.NumberValue); ok {
			val := float64(num)
			if val == math.Trunc(val) {
				return lang.BoolValue(int64(val)%2 == 0), nil
			}
		}
		return lang.BoolValue(false), nil
	}
	return name, fn
}

// isOdd returns the function type.isOdd.
// Checks if an integer is odd.

// isOdd returns the function type.isOdd.
// Checks if an integer is odd.
func isOdd() (string, lang.Function) {
	name := "isOdd"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		if num, ok := args[0].(lang.NumberValue); ok {
			val := float64(num)
			if val == math.Trunc(val) {
				return lang.BoolValue(int64(val)%2 != 0), nil
			}
		}
		return lang.BoolValue(false), nil
	}
	return name, fn
}

// isNaN returns the function type.isNan.
// Checks if a number is NaN (Not a Number).

// isNaN returns the function type.isNan.
// Checks if a number is NaN (Not a Number).
func isNaN() (string, lang.Function) {
	name := "isNan"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		if num, ok := args[0].(lang.NumberValue); ok {
			return lang.BoolValue(math.IsNaN(float64(num))), nil
		}
		return lang.BoolValue(false), nil
	}
	return name, fn
}

// isInfinite returns the function type.isInfinite.
// Checks if a number is infinite.

// isInfinite returns the function type.isInfinite.
// Checks if a number is infinite.
func isInfinite() (string, lang.Function) {
	name := "isInfinite"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		if num, ok := args[0].(lang.NumberValue); ok {
			return lang.BoolValue(math.IsInf(float64(num), 0)), nil
		}
		return lang.BoolValue(false), nil
	}
	return name, fn
}

// isFinite returns the function type.isFinite.
// Checks if a number is finite (not NaN or infinite).

// isFinite returns the function type.isFinite.
// Checks if a number is finite (not NaN or infinite).
func isFinite() (string, lang.Function) {
	name := "isFinite"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		if num, ok := args[0].(lang.NumberValue); ok {
			val := float64(num)
			return lang.BoolValue(!math.IsNaN(val) && !math.IsInf(val, 0)), nil
		}
		return lang.BoolValue(false), nil
	}
	return name, fn
}

// String Type Checking

// isNumericString returns the function type.isNumericString.
// Checks if a string represents a valid number.
func isNumericString() (string, lang.Function) {
	name := "isNumericString"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		if str, ok := args[0].(lang.StringValue); ok {
			s := strings.TrimSpace(string(str))
			if s == "" {
				return lang.BoolValue(false), nil
			}
			_, err := strconv.ParseFloat(s, 64)
			return lang.BoolValue(err == nil), nil
		}
		return lang.BoolValue(false), nil
	}
	return name, fn
}

// isAlpha returns the function type.isAlpha.
// Checks if a string contains only alphabetic characters.

// isAlpha returns the function type.isAlpha.
// Checks if a string contains only alphabetic characters.
func isAlpha() (string, lang.Function) {
	name := "isAlpha"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		if str, ok := args[0].(lang.StringValue); ok {
			s := string(str)
			if s == "" {
				return lang.BoolValue(false), nil
			}
			for _, r := range s {
				if !unicode.IsLetter(r) {
					return lang.BoolValue(false), nil
				}
			}
			return lang.BoolValue(true), nil
		}
		return lang.BoolValue(false), nil
	}
	return name, fn
}

// isAlphaNumeric returns the function type.isAlphanumeric.
// Checks if a string contains only alphanumeric characters.

// isAlphaNumeric returns the function type.isAlphanumeric.
// Checks if a string contains only alphanumeric characters.
func isAlphaNumeric() (string, lang.Function) {
	name := "isAlphanumeric"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		if str, ok := args[0].(lang.StringValue); ok {
			s := string(str)
			if s == "" {
				return lang.BoolValue(false), nil
			}
			for _, r := range s {
				if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
					return lang.BoolValue(false), nil
				}
			}
			return lang.BoolValue(true), nil
		}
		return lang.BoolValue(false), nil
	}
	return name, fn
}

// isDigit returns the function type.isDigit.
// Checks if a string contains only digit characters.

// isDigit returns the function type.isDigit.
// Checks if a string contains only digit characters.
func isDigit() (string, lang.Function) {
	name := "isDigit"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		if str, ok := args[0].(lang.StringValue); ok {
			s := string(str)
			if s == "" {
				return lang.BoolValue(false), nil
			}
			for _, r := range s {
				if !unicode.IsDigit(r) {
					return lang.BoolValue(false), nil
				}
			}
			return lang.BoolValue(true), nil
		}
		return lang.BoolValue(false), nil
	}
	return name, fn
}

// isLower returns the function type.isLower.
// Checks if a string is in lowercase and contains letters.

// isLower returns the function type.isLower.
// Checks if a string is in lowercase and contains letters.
func isLower() (string, lang.Function) {
	name := "isLower"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		if str, ok := args[0].(lang.StringValue); ok {
			s := string(str)
			if s == "" {
				return lang.BoolValue(false), nil
			}
			return lang.BoolValue(s == strings.ToLower(s) && strings.ContainsAny(s, "abcdefghijklmnopqrstuvwxyz")), nil
		}
		return lang.BoolValue(false), nil
	}
	return name, fn
}

// isUpper returns the function type.isUpper.
// Checks if a string is in uppercase and contains letters.

// isUpper returns the function type.isUpper.
// Checks if a string is in uppercase and contains letters.
func isUpper() (string, lang.Function) {
	name := "isUpper"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		if str, ok := args[0].(lang.StringValue); ok {
			s := string(str)
			if s == "" {
				return lang.BoolValue(false), nil
			}
			return lang.BoolValue(s == strings.ToUpper(s) && strings.ContainsAny(s, "ABCDEFGHIJKLMNOPQRSTUVWXYZ")), nil
		}
		return lang.BoolValue(false), nil
	}
	return name, fn
}

// isWhitespace returns the function type.isWhitespace.
// Checks if a string contains only whitespace characters.

// isWhitespace returns the function type.isWhitespace.
// Checks if a string contains only whitespace characters.
func isWhitespace() (string, lang.Function) {
	name := "isWhitespace"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		if str, ok := args[0].(lang.StringValue); ok {
			s := string(str)
			if s == "" {
				return lang.BoolValue(false), nil
			}
			for _, r := range s {
				if !unicode.IsSpace(r) {
					return lang.BoolValue(false), nil
				}
			}
			return lang.BoolValue(true), nil
		}
		return lang.BoolValue(false), nil
	}
	return name, fn
}

// Format Validation

// isEmail returns the function type.isEmail.
// Validates if a string is a properly formatted email address.
func isEmail() (string, lang.Function) {
	name := "isEmail"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		if str, ok := args[0].(lang.StringValue); ok {
			s := string(str)
			// Simple email regex
			emailRegex := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
			matched, err := regexp.MatchString(emailRegex, s)
			if err != nil {
				return nil, fmt.Errorf("%s: regex error: %w", name, err)
			}
			return lang.BoolValue(matched), nil
		}
		return lang.BoolValue(false), nil
	}
	return name, fn
}

// isURL returns the function type.isUrl.
// Validates if a string is a properly formatted URL.

// isURL returns the function type.isUrl.
// Validates if a string is a properly formatted URL.
func isURL() (string, lang.Function) {
	name := "isUrl"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		if str, ok := args[0].(lang.StringValue); ok {
			s := string(str)
			// Simple URL regex
			urlRegex := `^https?://[a-zA-Z0-9.-]+(?:\.[a-zA-Z]{2,})?(?:/.*)?$`
			matched, err := regexp.MatchString(urlRegex, s)
			if err != nil {
				return nil, fmt.Errorf("%s: regex error: %w", name, err)
			}
			return lang.BoolValue(matched), nil
		}
		return lang.BoolValue(false), nil
	}
	return name, fn
}

// isIPAddress returns the function type.isIpAddress.
// Validates if a string is a valid IP address (IPv4 or IPv6).

// isIPAddress returns the function type.isIpAddress.
// Validates if a string is a valid IP address (IPv4 or IPv6).
func isIPAddress() (string, lang.Function) {
	name := "isIpAddress"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		if str, ok := args[0].(lang.StringValue); ok {
			s := string(str)
			// IPv4 regex
			ipv4Regex := `^(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)$`
			// IPv6 regex (simplified)
			ipv6Regex := `^(?:[0-9a-fA-F]{1,4}:){7}[0-9a-fA-F]{1,4}$|^::1$|^::$`

			ipv4Match, err1 := regexp.MatchString(ipv4Regex, s)
			if err1 != nil {
				return nil, fmt.Errorf("%s: IPv4 regex error: %w", name, err1)
			}
			ipv6Match, err2 := regexp.MatchString(ipv6Regex, s)
			if err2 != nil {
				return nil, fmt.Errorf("%s: IPv6 regex error: %w", name, err2)
			}

			return lang.BoolValue(ipv4Match || ipv6Match), nil
		}
		return lang.BoolValue(false), nil
	}
	return name, fn
}

// isUUID returns the function type.isUUID.
// Validates if a string is a properly formatted UUID.

// isUUID returns the function type.isUUID.
// Validates if a string is a properly formatted UUID.
func isUUID() (string, lang.Function) {
	name := "isUUID"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		if str, ok := args[0].(lang.StringValue); ok {
			s := string(str)
			// UUID regex
			uuidRegex := `^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`
			matched, err := regexp.MatchString(uuidRegex, s)
			if err != nil {
				return nil, fmt.Errorf("%s: regex error: %w", name, err)
			}
			return lang.BoolValue(matched), nil
		}
		return lang.BoolValue(false), nil
	}
	return name, fn
}

// isJSON returns the function type.isJSON.
// Validates if a string is valid JSON.

// isJSON returns the function type.isJSON.
// Validates if a string is valid JSON.
func isJSON() (string, lang.Function) {
	name := "isJSON"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		if str, ok := args[0].(lang.StringValue); ok {
			s := strings.TrimSpace(string(str))
			if s == "" {
				return lang.BoolValue(false), nil
			}
			var tmp any
			if err := json.Unmarshal([]byte(s), &tmp); err != nil {
				return lang.BoolValue(false), nil
			}
			return lang.BoolValue(true), nil
		}
		return lang.BoolValue(false), nil
	}
	return name, fn
}

// isBase64 returns the function type.isBase64.
// Validates if a string is properly formatted Base64.

// isBase64 returns the function type.isBase64.
// Validates if a string is properly formatted Base64.
func isBase64() (string, lang.Function) {
	name := "isBase64"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		if str, ok := args[0].(lang.StringValue); ok {
			s := string(str)
			if _, err := base64.StdEncoding.DecodeString(s); err == nil {
				return lang.BoolValue(true), nil
			}
			if _, err := base64.RawStdEncoding.DecodeString(s); err == nil {
				return lang.BoolValue(true), nil
			}
			return lang.BoolValue(false), nil
		}
		return lang.BoolValue(false), nil
	}
	return name, fn
}

// isHex returns the function type.isHex.
// Validates if a string contains only hexadecimal characters.

// isHex returns the function type.isHex.
// Validates if a string contains only hexadecimal characters.
func isHex() (string, lang.Function) {
	name := "isHex"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		if str, ok := args[0].(lang.StringValue); ok {
			s := string(str)
			if s == "" {
				return lang.BoolValue(false), nil
			}
			// Hex regex
			hexRegex := `^[0-9a-fA-F]+$`
			matched, err := regexp.MatchString(hexRegex, s)
			if err != nil {
				return nil, fmt.Errorf("%s: regex error: %w", name, err)
			}
			return lang.BoolValue(matched), nil
		}
		return lang.BoolValue(false), nil
	}
	return name, fn
}

// Collection Type Checking

// hasLength returns the function type.hasLength.
// Checks if a value has a length property (string, list, or map).
func hasLength() (string, lang.Function) {
	name := "hasLength"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		switch args[0].(type) {
		case lang.StringValue, lang.ListValue, lang.MapValue:
			return lang.BoolValue(true), nil
		default:
			return lang.BoolValue(false), nil
		}
	}
	return name, fn
}

// Range Checking

// isInRange returns the function type.isInRange.
// Checks if a number falls within a specified range (inclusive).
func isInRange() (string, lang.Function) {
	name := "isInRange"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 3 {
			return nil, lib.ArgumentError(name, 3)
		}
		value, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: value %w", name, err)
		}
		min, err := lib.ToNumber(args[1])
		if err != nil {
			return nil, fmt.Errorf("%s: min %w", name, err)
		}
		max, err := lib.ToNumber(args[2])
		if err != nil {
			return nil, fmt.Errorf("%s: max %w", name, err)
		}
		if min > max {
			return nil, fmt.Errorf("%s: min cannot be greater than max", name)
		}
		return lang.BoolValue(value >= min && value <= max), nil
	}
	return name, fn
}

// isLengthInRange returns the function type.isLengthInRange.
// Checks if the length of a string/list/map falls within a range.

// isLengthInRange returns the function type.isLengthInRange.
// Checks if the length of a string/list/map falls within a range.
func isLengthInRange() (string, lang.Function) {
	name := "isLengthInRange"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 3 {
			return nil, lib.ArgumentError(name, 3)
		}
		var length float64
		switch v := args[0].(type) {
		case lang.StringValue:
			length = float64(len(string(v)))
		case lang.ListValue:
			length = float64(len(v))
		case lang.MapValue:
			length = float64(len(v))
		default:
			return nil, fmt.Errorf("%s: argument must be string, list, or map", name)
		}
		min, err := lib.ToNumber(args[1])
		if err != nil {
			return nil, fmt.Errorf("%s: min %w", name, err)
		}
		max, err := lib.ToNumber(args[2])
		if err != nil {
			return nil, fmt.Errorf("%s: max %w", name, err)
		}
		if min < 0 {
			return nil, fmt.Errorf("%s: min cannot be negative", name)
		}
		if min > max {
			return nil, fmt.Errorf("%s: min cannot be greater than max", name)
		}
		return lang.BoolValue(length >= min && length <= max), nil
	}
	return name, fn
}

// Type Conversion Checking

// canConvertToNumber returns the function type.canConvertToNumber.
// Checks if a value can be converted to a number.
func canConvertToNumber() (string, lang.Function) {
	name := "canConvertToNumber"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		switch v := args[0].(type) {
		case lang.NumberValue:
			return lang.BoolValue(true), nil
		case lang.StringValue:
			s := strings.TrimSpace(string(v))
			if s == "" {
				return lang.BoolValue(false), nil
			}
			_, err := strconv.ParseFloat(s, 64)
			return lang.BoolValue(err == nil), nil
		case lang.BoolValue:
			return lang.BoolValue(true), nil
		default:
			return lang.BoolValue(false), nil
		}
	}
	return name, fn
}

// canConvertToString returns the function type.canConvertToString.
// Checks if a value can be converted to a string.

// canConvertToString returns the function type.canConvertToString.
// Checks if a value can be converted to a string.
func canConvertToString() (string, lang.Function) {
	name := "canConvertToString"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		switch args[0].(type) {
		case nil:
			return lang.BoolValue(false), nil
		default:
			return lang.BoolValue(true), nil
		}
	}
	return name, fn
}

// canConvertToBool returns the function type.canConvertToBool.
// Checks if a value can be converted to a boolean.

// canConvertToBool returns the function type.canConvertToBool.
// Checks if a value can be converted to a boolean.
func canConvertToBool() (string, lang.Function) {
	name := "canConvertToBool"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		switch args[0].(type) {
		case nil:
			return lang.BoolValue(false), nil
		default:
			return lang.BoolValue(true), nil
		}
	}
	return name, fn
}

// Comparison Helpers
func deepEqual(a, b lang.Value) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	switch va := a.(type) {
	case lang.BoolValue:
		if vb, ok := b.(lang.BoolValue); ok {
			return bool(va) == bool(vb)
		}
	case lang.NumberValue:
		if vb, ok := b.(lang.NumberValue); ok {
			return float64(va) == float64(vb)
		}
	case lang.StringValue:
		if vb, ok := b.(lang.StringValue); ok {
			return string(va) == string(vb)
		}
	case lang.ListValue:
		if vb, ok := b.(lang.ListValue); ok {
			if len(va) != len(vb) {
				return false
			}
			for i := range va {
				if !deepEqual(va[i], vb[i]) {
					return false
				}
			}
			return true
		}
	case lang.MapValue:
		if vb, ok := b.(lang.MapValue); ok {
			if len(va) != len(vb) {
				return false
			}
			for key, valueA := range va {
				if valueB, exists := vb[key]; exists {
					if !deepEqual(valueA, valueB) {
						return false
					}
				} else {
					return false
				}
			}
			return true
		}
	}
	return false
}

// areEqual returns the function type.areEqual.
// Performs deep equality comparison between two values.

// areEqual returns the function type.areEqual.
// Performs deep equality comparison between two values.
func areEqual() (string, lang.Function) {
	name := "areEqual"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 2 {
			return nil, lib.ArgumentError(name, 2)
		}
		return lang.BoolValue(deepEqual(args[0], args[1])), nil
	}
	return name, fn
}

// areStrictEqual returns the function type.areStrictEqual.
// Performs strict equality comparison (same type and value).

// areStrictEqual returns the function type.areStrictEqual.
// Performs strict equality comparison (same type and value).
func areStrictEqual() (string, lang.Function) {
	name := "areStrictEqual"
	_, toTypeOf := typeOf()
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 2 {
			return nil, lib.ArgumentError(name, 2)
		}
		// Check type first
		type1, err := toTypeOf([]lang.Value{args[0]})
		if err != nil {
			return nil, fmt.Errorf("%s: error getting type of first argument: %w", name, err)
		}
		type2, err := toTypeOf([]lang.Value{args[1]})
		if err != nil {
			return nil, fmt.Errorf("%s: error getting type of second argument: %w", name, err)
		}
		if type1 != type2 {
			return lang.BoolValue(false), nil
		}
		return lang.BoolValue(deepEqual(args[0], args[1])), nil
	}
	return name, fn
}

// typeFunctions lists the functions of this library.
var typeFunctions = []func() (string, lang.Function){
	// Basic type checking
	typeOf,
	isNull,
	isDefined,
	isEmpty,
	isNotEmpty,

	// Primitive types
	isBool,
	isNumber,
	isString,
	isList,
	isMap,
	isArray,  // Alias
	isObject, // Alias

	// Number types
	isInteger,
	isFloat,
	isPositive,
	isNegative,
	isZero,
	isEven,
	isOdd,
	isNaN,
	isInfinite,
	isFinite,

	// String types
	isNumericString,
	isAlpha,
	isAlphaNumeric,
	isDigit,
	isLower,
	isUpper,
	isWhitespace,

	// Format validation
	isEmail,
	isURL,
	isIPAddress,
	isUUID,
	isJSON,
	isBase64,
	isHex,

	// Collection checking
	hasLength,

	// Range checking
	isInRange,
	isLengthInRange,

	// Conversion checking
	canConvertToNumber,
	canConvertToString,
	canConvertToBool,

	// Comparison
	areEqual,
	areStrictEqual,
}

// Export returns the functions of this library by their names.
func Export() map[string]lang.Function {
	out := make(map[string]lang.Function)
	for _, value := range typeFunctions {
		name, fn := value()
		out[name] = fn
	}
	return out
}
