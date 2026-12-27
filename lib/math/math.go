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

// Package math provides the functions of the library math.
package math

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
	"sort"
	"time"

	"github.com/vedadiyan/exql/lang"
	"github.com/vedadiyan/exql/lib"
)

// Abs returns the function math.abs.
// Returns the absolute value of a number.

// Abs returns the function math.abs.
// Returns the absolute value of a number.
func Abs() (string, lang.Function) {
	name := "abs"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		num, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return lang.NumberValue(math.Abs(num)), nil
	}
	return name, fn
}

// Sign returns the function math.sign.
// Returns the sign of a number.

// Sign returns the function math.sign.
// Returns the sign of a number.
func Sign() (string, lang.Function) {
	name := "sign"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		num, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if num > 0 {
			return lang.NumberValue(1), nil
		} else if num < 0 {
			return lang.NumberValue(-1), nil
		}
		return lang.NumberValue(0), nil
	}
	return name, fn
}

// Max returns the function math.max.
// Returns the largest of the given numbers.

// Max returns the function math.max.
// Returns the largest of the given numbers.
func Max() (string, lang.Function) {
	name := "max"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) == 0 {
			return nil, lib.ArgumentErrorMin(name, 1)
		}
		max, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: argument 0 %w", name, err)
		}
		for i := 1; i < len(args); i++ {
			val, err := lib.ToNumber(args[i])
			if err != nil {
				return nil, fmt.Errorf("%s: argument %d %w", name, i, err)
			}
			if val > max {
				max = val
			}
		}
		return lang.NumberValue(max), nil
	}
	return name, fn
}

// Min returns the function math.min.
// Returns the smallest of the given numbers.

// Min returns the function math.min.
// Returns the smallest of the given numbers.
func Min() (string, lang.Function) {
	name := "min"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) == 0 {
			return nil, lib.ArgumentErrorMin(name, 1)
		}
		min, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: argument 0 %w", name, err)
		}
		for i := 1; i < len(args); i++ {
			val, err := lib.ToNumber(args[i])
			if err != nil {
				return nil, fmt.Errorf("%s: argument %d %w", name, i, err)
			}
			if val < min {
				min = val
			}
		}
		return lang.NumberValue(min), nil
	}
	return name, fn
}

// Clamp returns the function math.clamp.
// Constrains a value within a range.

// Clamp returns the function math.clamp.
// Constrains a value within a range.
func Clamp() (string, lang.Function) {
	name := "clamp"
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
		if value < min {
			return lang.NumberValue(min), nil
		}
		if value > max {
			return lang.NumberValue(max), nil
		}
		return lang.NumberValue(value), nil
	}
	return name, fn
}

// Ceil returns the function math.ceil.
// Rounds a number up to the nearest integer.

// Ceil returns the function math.ceil.
// Rounds a number up to the nearest integer.
func Ceil() (string, lang.Function) {
	name := "ceil"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		num, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return lang.NumberValue(math.Ceil(num)), nil
	}
	return name, fn
}

// Floor returns the function math.floor.
// Rounds a number down to the nearest integer.

// Floor returns the function math.floor.
// Rounds a number down to the nearest integer.
func Floor() (string, lang.Function) {
	name := "floor"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		num, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return lang.NumberValue(math.Floor(num)), nil
	}
	return name, fn
}

// Round returns the function math.round.
// Rounds a number to the nearest integer or specified decimal places.

// Round returns the function math.round.
// Rounds a number to the nearest integer or specified decimal places.
func Round() (string, lang.Function) {
	name := "round"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) < 1 || len(args) > 2 {
			return nil, lib.ArgumentErrorRange(name, 1, 2)
		}
		value, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: value %w", name, err)
		}
		precision := 0
		if len(args) == 2 {
			precisionFloat, err := lib.ToNumber(args[1])
			if err != nil {
				return nil, fmt.Errorf("%s: precision %w", name, err)
			}
			precision = int(precisionFloat)
		}
		if precision == 0 {
			return lang.NumberValue(math.Round(value)), nil
		}
		multiplier := math.Pow(10, float64(precision))
		return lang.NumberValue(math.Round(value*multiplier) / multiplier), nil
	}
	return name, fn
}

// Trunc returns the function math.trunc.
// Truncates the decimal part of a number.

// Trunc returns the function math.trunc.
// Truncates the decimal part of a number.
func Trunc() (string, lang.Function) {
	name := "trunc"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		num, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return lang.NumberValue(math.Trunc(num)), nil
	}
	return name, fn
}

// Pow returns the function math.pow.
// Raises a number to a power.

// Pow returns the function math.pow.
// Raises a number to a power.
func Pow() (string, lang.Function) {
	name := "pow"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 2 {
			return nil, lib.ArgumentError(name, 2)
		}
		base, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: base %w", name, err)
		}
		exponent, err := lib.ToNumber(args[1])
		if err != nil {
			return nil, fmt.Errorf("%s: exponent %w", name, err)
		}
		return lang.NumberValue(math.Pow(base, exponent)), nil
	}
	return name, fn
}

// Sqrt returns the function math.sqrt.
// Returns the square root of a number.

// Sqrt returns the function math.sqrt.
// Returns the square root of a number.
func Sqrt() (string, lang.Function) {
	name := "sqrt"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		num, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if num < 0 {
			return lang.NumberValue(math.NaN()), nil
		}
		return lang.NumberValue(math.Sqrt(num)), nil
	}
	return name, fn
}

// Cbrt returns the function math.cbrt.
// Returns the cube root of a number.

// Cbrt returns the function math.cbrt.
// Returns the cube root of a number.
func Cbrt() (string, lang.Function) {
	name := "cbrt"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		num, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return lang.NumberValue(math.Cbrt(num)), nil
	}
	return name, fn
}

// Exp returns the function math.exp.
// Returns e raised to the power of the given number.

// Exp returns the function math.exp.
// Returns e raised to the power of the given number.
func Exp() (string, lang.Function) {
	name := "exp"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		num, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return lang.NumberValue(math.Exp(num)), nil
	}
	return name, fn
}

// Exp2 returns the function math.exp2.
// Returns 2 raised to the power of the given number.

// Exp2 returns the function math.exp2.
// Returns 2 raised to the power of the given number.
func Exp2() (string, lang.Function) {
	name := "exp2"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		num, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return lang.NumberValue(math.Exp2(num)), nil
	}
	return name, fn
}

// Log returns the function math.log.
// Returns the natural logarithm (base e) of a number.

// Log returns the function math.log.
// Returns the natural logarithm (base e) of a number.
func Log() (string, lang.Function) {
	name := "log"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		num, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if num <= 0 {
			return lang.NumberValue(math.NaN()), nil
		}
		return lang.NumberValue(math.Log(num)), nil
	}
	return name, fn
}

// Log10 returns the function math.log10.
// Returns the base-10 logarithm of a number.

// Log10 returns the function math.log10.
// Returns the base-10 logarithm of a number.
func Log10() (string, lang.Function) {
	name := "log10"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		num, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if num <= 0 {
			return lang.NumberValue(math.NaN()), nil
		}
		return lang.NumberValue(math.Log10(num)), nil
	}
	return name, fn
}

// Log2 returns the function math.log2.
// Returns the base-2 logarithm of a number.

// Log2 returns the function math.log2.
// Returns the base-2 logarithm of a number.
func Log2() (string, lang.Function) {
	name := "log2"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		num, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if num <= 0 {
			return lang.NumberValue(math.NaN()), nil
		}
		return lang.NumberValue(math.Log2(num)), nil
	}
	return name, fn
}

// Sin returns the function math.sin.
// Returns the sine of an angle in radians.

// Sin returns the function math.sin.
// Returns the sine of an angle in radians.
func Sin() (string, lang.Function) {
	name := "sin"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		num, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return lang.NumberValue(math.Sin(num)), nil
	}
	return name, fn
}

// Cos returns the function math.cos.
// Returns the cosine of an angle in radians.

// Cos returns the function math.cos.
// Returns the cosine of an angle in radians.
func Cos() (string, lang.Function) {
	name := "cos"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		num, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return lang.NumberValue(math.Cos(num)), nil
	}
	return name, fn
}

// Tan returns the function math.tan.
// Returns the tangent of an angle in radians.

// Tan returns the function math.tan.
// Returns the tangent of an angle in radians.
func Tan() (string, lang.Function) {
	name := "tan"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		num, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return lang.NumberValue(math.Tan(num)), nil
	}
	return name, fn
}

// Asin returns the function math.asin.
// Returns the arcsine of a value in radians.

// Asin returns the function math.asin.
// Returns the arcsine of a value in radians.
func Asin() (string, lang.Function) {
	name := "asin"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		num, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if num < -1 || num > 1 {
			return lang.NumberValue(math.NaN()), nil
		}
		return lang.NumberValue(math.Asin(num)), nil
	}
	return name, fn
}

// Acos returns the function math.acos.
// Returns the arccosine of a value in radians.

// Acos returns the function math.acos.
// Returns the arccosine of a value in radians.
func Acos() (string, lang.Function) {
	name := "acos"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		num, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if num < -1 || num > 1 {
			return lang.NumberValue(math.NaN()), nil
		}
		return lang.NumberValue(math.Acos(num)), nil
	}
	return name, fn
}

// Atan returns the function math.atan.
// Returns the arctangent of a value in radians.

// Atan returns the function math.atan.
// Returns the arctangent of a value in radians.
func Atan() (string, lang.Function) {
	name := "atan"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		num, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return lang.NumberValue(math.Atan(num)), nil
	}
	return name, fn
}

// Atan2 returns the function math.atan2.
// Returns the angle from the X-axis to a point (x,y) in radians.

// Atan2 returns the function math.atan2.
// Returns the angle from the X-axis to a point (x,y) in radians.
func Atan2() (string, lang.Function) {
	name := "atan2"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 2 {
			return nil, lib.ArgumentError(name, 2)
		}
		y, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: y %w", name, err)
		}
		x, err := lib.ToNumber(args[1])
		if err != nil {
			return nil, fmt.Errorf("%s: x %w", name, err)
		}
		return lang.NumberValue(math.Atan2(y, x)), nil
	}
	return name, fn
}

// Sinh returns the function math.sinh.
// Returns the hyperbolic sine of a number.

// Sinh returns the function math.sinh.
// Returns the hyperbolic sine of a number.
func Sinh() (string, lang.Function) {
	name := "sinh"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		num, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return lang.NumberValue(math.Sinh(num)), nil
	}
	return name, fn
}

// Cosh returns the function math.cosh.
// Returns the hyperbolic cosine of a number.

// Cosh returns the function math.cosh.
// Returns the hyperbolic cosine of a number.
func Cosh() (string, lang.Function) {
	name := "cosh"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		num, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return lang.NumberValue(math.Cosh(num)), nil
	}
	return name, fn
}

// Tanh returns the function math.tanh.
// Returns the hyperbolic tangent of a number.

// Tanh returns the function math.tanh.
// Returns the hyperbolic tangent of a number.
func Tanh() (string, lang.Function) {
	name := "tanh"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		num, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return lang.NumberValue(math.Tanh(num)), nil
	}
	return name, fn
}

// Radians returns the function math.radians.
// Converts degrees to radians.

// Radians returns the function math.radians.
// Converts degrees to radians.
func Radians() (string, lang.Function) {
	name := "radians"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		degrees, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return lang.NumberValue(degrees * math.Pi / 180), nil
	}
	return name, fn
}

// Degrees returns the function math.degrees.
// Converts radians to degrees.

// Degrees returns the function math.degrees.
// Converts radians to degrees.
func Degrees() (string, lang.Function) {
	name := "degrees"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		radians, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return lang.NumberValue(radians * 180 / math.Pi), nil
	}
	return name, fn
}

// Sum returns the function math.sum.
// Calculates the sum of numbers or arrays.

// Sum returns the function math.sum.
// Calculates the sum of numbers or arrays.
func Sum() (string, lang.Function) {
	name := "sum"
	fn := func(args []lang.Value) (lang.Value, error) {
		sum := 0.0
		for i, arg := range args {
			if list, ok := arg.(lang.ListValue); ok {
				for j, item := range list {
					val, err := lib.ToNumber(item)
					if err != nil {
						return nil, fmt.Errorf("%s: list argument %d item %d %w", name, i, j, err)
					}
					sum += val
				}
			} else {
				val, err := lib.ToNumber(arg)
				if err != nil {
					return nil, fmt.Errorf("%s: argument %d %w", name, i, err)
				}
				sum += val
			}
		}
		return lang.NumberValue(sum), nil
	}
	return name, fn
}

// Mean returns the function math.mean.
// Calculates the arithmetic mean (average).

// Mean returns the function math.mean.
// Calculates the arithmetic mean (average).
func Mean() (string, lang.Function) {
	name := "mean"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) == 0 {
			return nil, lib.ArgumentErrorMin(name, 1)
		}
		count := 0
		sum := 0.0
		for i, arg := range args {
			if list, ok := arg.(lang.ListValue); ok {
				for j, item := range list {
					val, err := lib.ToNumber(item)
					if err != nil {
						return nil, fmt.Errorf("%s: list argument %d item %d %w", name, i, j, err)
					}
					sum += val
					count++
				}
			} else {
				val, err := lib.ToNumber(arg)
				if err != nil {
					return nil, fmt.Errorf("%s: argument %d %w", name, i, err)
				}
				sum += val
				count++
			}
		}
		if count == 0 {
			return nil, fmt.Errorf("%s: no numeric values found", name)
		}
		return lang.NumberValue(sum / float64(count)), nil
	}
	return name, fn
}

// Median returns the function math.median.
// Calculates the median (middle value).

// Median returns the function math.median.
// Calculates the median (middle value).
func Median() (string, lang.Function) {
	name := "median"
	fn := func(args []lang.Value) (lang.Value, error) {
		var values []float64
		for i, arg := range args {
			if list, ok := arg.(lang.ListValue); ok {
				for j, item := range list {
					val, err := lib.ToNumber(item)
					if err != nil {
						return nil, fmt.Errorf("%s: list argument %d item %d %w", name, i, j, err)
					}
					values = append(values, val)
				}
			} else {
				val, err := lib.ToNumber(arg)
				if err != nil {
					return nil, fmt.Errorf("%s: argument %d %w", name, i, err)
				}
				values = append(values, val)
			}
		}
		if len(values) == 0 {
			return nil, fmt.Errorf("%s: no numeric values found", name)
		}
		sort.Float64s(values)
		n := len(values)
		if n%2 == 0 {
			return lang.NumberValue((values[n/2-1] + values[n/2]) / 2), nil
		}
		return lang.NumberValue(values[n/2]), nil
	}
	return name, fn
}

// Mode returns the function math.mode.
// Finds the most frequently occurring value.

// Mode returns the function math.mode.
// Finds the most frequently occurring value.
func Mode() (string, lang.Function) {
	name := "mode"
	fn := func(args []lang.Value) (lang.Value, error) {
		frequency := make(map[float64]int)
		for i, arg := range args {
			if list, ok := arg.(lang.ListValue); ok {
				for j, item := range list {
					val, err := lib.ToNumber(item)
					if err != nil {
						return nil, fmt.Errorf("%s: list argument %d item %d %w", name, i, j, err)
					}
					frequency[val]++
				}
			} else {
				val, err := lib.ToNumber(arg)
				if err != nil {
					return nil, fmt.Errorf("%s: argument %d %w", name, i, err)
				}
				frequency[val]++
			}
		}
		if len(frequency) == 0 {
			return nil, errors.New("mode: no numeric values found")
		}
		var mode float64
		maxFreq := 0
		for val, freq := range frequency {
			if freq > maxFreq {
				maxFreq = freq
				mode = val
			}
		}
		return lang.NumberValue(mode), nil
	}
	return name, fn
}

// Variance returns the function math.variance.
// Calculates the sample variance.

// Variance returns the function math.variance.
// Calculates the sample variance.
func Variance() (string, lang.Function) {
	name := "variance"
	fn := func(args []lang.Value) (lang.Value, error) {
		_, meanFunc := Mean()
		meanVal, err := meanFunc(args)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		mean, _ := lib.ToNumber(meanVal)
		var values []float64
		for i, arg := range args {
			if list, ok := arg.(lang.ListValue); ok {
				for j, item := range list {
					val, err := lib.ToNumber(item)
					if err != nil {
						return nil, fmt.Errorf("%s: list argument %d item %d %w", name, i, j, err)
					}
					values = append(values, val)
				}
			} else {
				val, err := lib.ToNumber(arg)
				if err != nil {
					return nil, fmt.Errorf("%s: argument %d %w", name, i, err)
				}
				values = append(values, val)
			}
		}
		if len(values) <= 1 {
			return lang.NumberValue(0), nil
		}
		sumSquaredDiff := 0.0
		for _, val := range values {
			diff := val - mean
			sumSquaredDiff += diff * diff
		}
		return lang.NumberValue(sumSquaredDiff / float64(len(values)-1)), nil
	}
	return name, fn
}

// StdDev returns the function math.stddev.
// Calculates the sample standard deviation.

// StdDev returns the function math.stddev.
// Calculates the sample standard deviation.
func StdDev() (string, lang.Function) {
	name := "stddev"
	fn := func(args []lang.Value) (lang.Value, error) {
		_, varianceFunc := Variance()
		varianceVal, err := varianceFunc(args)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		variance, _ := lib.ToNumber(varianceVal)
		return lang.NumberValue(math.Sqrt(variance)), nil
	}
	return name, fn
}

// Random returns the function math.random.
// Generates random numbers.

// Random returns the function math.random.
// Generates random numbers.
func Random() (string, lang.Function) {
	name := "random"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) == 0 {
			return lang.NumberValue(rand.Float64()), nil
		}
		if len(args) == 1 {
			maxVal, err := lib.ToNumber(args[0])
			if err != nil {
				return nil, fmt.Errorf("%s: max %w", name, err)
			}
			max := int(maxVal)
			if max <= 0 {
				return lang.NumberValue(0), nil
			}
			return lang.NumberValue(float64(rand.Intn(max))), nil
		}
		if len(args) == 2 {
			minVal, err := lib.ToNumber(args[0])
			if err != nil {
				return nil, fmt.Errorf("%s: min %w", name, err)
			}
			maxVal, err := lib.ToNumber(args[1])
			if err != nil {
				return nil, fmt.Errorf("%s: max %w", name, err)
			}
			min := int(minVal)
			max := int(maxVal)
			if max <= min {
				return lang.NumberValue(float64(min)), nil
			}
			return lang.NumberValue(float64(rand.Intn(max-min) + min)), nil
		}
		return nil, lib.ArgumentErrorMultiRange(name, []int{0, 1, 2})
	}
	return name, fn
}

// RandomSeed returns the function math.randomSeed.
// Sets the random number generator seed.

// RandomSeed returns the function math.randomSeed.
// Sets the random number generator seed.
func RandomSeed() (string, lang.Function) {
	name := "randomSeed"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) == 0 {
			rand.Seed(time.Now().UnixNano())
		} else if len(args) == 1 {
			seedVal, err := lib.ToNumber(args[0])
			if err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			seed := int64(seedVal)
			rand.Seed(seed)
		} else {
			return nil, lib.ArgumentErrorRange(name, 0, 1)
		}
		return lang.BoolValue(true), nil
	}
	return name, fn
}

// RandomFloat returns the function math.randomFloat.
// Generates random floating-point numbers.

// RandomFloat returns the function math.randomFloat.
// Generates random floating-point numbers.
func RandomFloat() (string, lang.Function) {
	name := "randomFloat"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) == 0 {
			return lang.NumberValue(rand.Float64()), nil
		}
		if len(args) == 1 {
			maxVal, err := lib.ToNumber(args[0])
			if err != nil {
				return nil, fmt.Errorf("%s: max %w", name, err)
			}
			return lang.NumberValue(rand.Float64() * maxVal), nil
		}
		if len(args) == 2 {
			minVal, err := lib.ToNumber(args[0])
			if err != nil {
				return nil, fmt.Errorf("%s: min %w", name, err)
			}
			maxVal, err := lib.ToNumber(args[1])
			if err != nil {
				return nil, fmt.Errorf("%s: max %w", name, err)
			}
			return lang.NumberValue(minVal + rand.Float64()*(maxVal-minVal)), nil
		}
		return nil, lib.ArgumentErrorMultiRange(name, []int{0, 1, 2})
	}
	return name, fn
}

// IsNaN returns the function math.isNan.
// Checks if a value is NaN (Not a Number).

// IsNaN returns the function math.isNan.
// Checks if a value is NaN (Not a Number).
func IsNaN() (string, lang.Function) {
	name := "isNan"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		num, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return lang.BoolValue(math.IsNaN(num)), nil
	}
	return name, fn
}

// IsInf returns the function math.isInf.
// Checks if a value is infinite.

// IsInf returns the function math.isInf.
// Checks if a value is infinite.
func IsInf() (string, lang.Function) {
	name := "isInf"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		num, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return lang.BoolValue(math.IsInf(num, 0)), nil
	}
	return name, fn
}

// IsFinite returns the function math.isFinite.
// Checks if a value is finite (not NaN or infinite).

// IsFinite returns the function math.isFinite.
// Checks if a value is finite (not NaN or infinite).
func IsFinite() (string, lang.Function) {
	name := "isFinite"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		num, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return lang.BoolValue(!math.IsNaN(num) && !math.IsInf(num, 0)), nil
	}
	return name, fn
}

// GCD returns the function math.gcd.
// Calculates the Greatest Common Divisor.

// GCD returns the function math.gcd.
// Calculates the Greatest Common Divisor.
func GCD() (string, lang.Function) {
	name := "gcd"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) < 2 {
			return nil, lib.ArgumentErrorMin(name, 2)
		}
		firstVal, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: argument 0 %w", name, err)
		}
		result := int(math.Abs(firstVal))
		for i := 1; i < len(args); i++ {
			val, err := lib.ToNumber(args[i])
			if err != nil {
				return nil, fmt.Errorf("%s: argument %d %w", name, i, err)
			}
			b := int(math.Abs(val))
			result = gcd(result, b)
		}
		return lang.NumberValue(float64(result)), nil
	}
	return name, fn
}

// LCM returns the function math.lcm.
// Calculates the Least Common Multiple.

// LCM returns the function math.lcm.
// Calculates the Least Common Multiple.
func LCM() (string, lang.Function) {
	name := "lcm"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) < 2 {
			return nil, lib.ArgumentErrorMin(name, 2)
		}
		firstVal, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: argument 0 %w", name, err)
		}
		result := int(math.Abs(firstVal))
		for i := 1; i < len(args); i++ {
			val, err := lib.ToNumber(args[i])
			if err != nil {
				return nil, fmt.Errorf("%s: argument %d %w", name, i, err)
			}
			b := int(math.Abs(val))
			result = lcm(result, b)
		}
		return lang.NumberValue(float64(result)), nil
	}
	return name, fn
}

// Factorial returns the function math.factorial.
// Calculates the factorial of a number.

// Factorial returns the function math.factorial.
// Calculates the factorial of a number.
func Factorial() (string, lang.Function) {
	name := "factorial"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 1 {
			return nil, lib.ArgumentError(name, 1)
		}
		num, err := lib.ToNumber(args[0])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		n := int(num)
		if n < 0 {
			return lang.NumberValue(math.NaN()), nil
		}
		if n == 0 || n == 1 {
			return lang.NumberValue(1), nil
		}
		result := 1
		for i := 2; i <= n; i++ {
			result *= i
		}
		return lang.NumberValue(float64(result)), nil
	}
	return name, fn
}

// Pi returns the function math.pi.
// Returns the value of π (pi).

// Pi returns the function math.pi.
// Returns the value of π (pi).
func Pi() (string, lang.Function) {
	name := "pi"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 0 {
			return nil, lib.ArgumentError(name, 0)
		}
		return lang.NumberValue(math.Pi), nil
	}
	return name, fn
}

// E returns the function math.e.
// Returns the value of e (Euler's number).

// E returns the function math.e.
// Returns the value of e (Euler's number).
func E() (string, lang.Function) {
	name := "e"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 0 {
			return nil, lib.ArgumentError(name, 0)
		}
		return lang.NumberValue(math.E), nil
	}
	return name, fn
}

// Phi returns the function math.phi.
// Returns the value of φ (golden ratio).

// Phi returns the function math.phi.
// Returns the value of φ (golden ratio).
func Phi() (string, lang.Function) {
	name := "phi"
	fn := func(args []lang.Value) (lang.Value, error) {
		if len(args) != 0 {
			return nil, lib.ArgumentError(name, 0)
		}
		return lang.NumberValue(math.Phi), nil
	}
	return name, fn
}

// gcd returns the greatest common divisor.
func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// lcm returns the least common multiple.
func lcm(a, b int) int {
	if a == 0 || b == 0 {
		return 0
	}
	return a * b / gcd(a, b)
}

// mathFunctions lists the functions of this library.
var mathFunctions = []func() (string, lang.Function){
	Abs,
	Sign,
	Max,
	Min,
	Clamp,
	Ceil,
	Floor,
	Round,
	Trunc,
	Pow,
	Sqrt,
	Cbrt,
	Exp,
	Exp2,
	Log,
	Log10,
	Log2,
	Sin,
	Cos,
	Tan,
	Asin,
	Acos,
	Atan,
	Atan2,
	Sinh,
	Cosh,
	Tanh,
	Radians,
	Degrees,
	Sum,
	Mean,
	Median,
	Mode,
	Variance,
	StdDev,
	Random,
	RandomSeed,
	RandomFloat,
	IsNaN,
	IsInf,
	IsFinite,
	GCD,
	LCM,
	Factorial,
	Pi,
	E,
	Phi,
}

// Export returns the functions of this library by their names.
func Export() map[string]lang.Function {
	out := make(map[string]lang.Function)
	for _, value := range mathFunctions {
		name, fn := value()
		out[name] = fn
	}
	return out
}
