# Changelog

## Unreleased

### Changed

These changes can alter the result of existing expressions.

- A function that does not exist is an error. It was `false` before, so `not ip.isBlockd(x)` was always true.
- Unknown characters, texts that are not closed and invalid numbers are errors. They ended the expression before, so `true && false` was true.
- `and` has a higher priority than `or`, and `not` has a lower one than comparisons: `not a == b` is `not (a == b)`.
- The right side of `and` and `or` is only evaluated if it matters.
- `<`, `<=`, `>` and `>=` return an error for values without an order, such as `null < 5`. They were compared as 0 before. Two texts that are not numbers are compared by their characters.
- `http.ip` returns the address of the connection without the port. It no longer uses `X-Forwarded-For` and `X-Real-IP`, which every client can set.
- `http.queryParam` returns a text, as documented, and not a list.
- `http.cookie` returns the value of the cookie as text, as documented, and not a map. `http.cookies` still returns all attributes.
- The escapes `\'`, `\"`, `\\`, `\n`, `\r` and `\t` in texts are replaced. Other backslashes stay as they are, so `'\d+'` has the same meaning as before.
- `http.routeValues` also understands the patterns of `net/http`, such as `/users/{id}`, and only returns parameters.

### Added

- The libraries `math` and `type` are part of `Exports` and `WithBuiltInLibrary`.
- Ranges: `list[1:3]`, `list[1:]`, `list[:3]`, and negative positions.
- `map[?]` returns all values of a map.
- `http.forwardedFor`.

### Fixed

- `http.headers`, `http.trailers`, `http.query`, `http.url` and `http.routeValues` return values that can be compared with texts, numbers and booleans.
- `['a b'] == ['a', 'b']` is false.
- Values of Go, such as `string` and `int`, are equal to the same value in an expression.
- `http` functions no longer panic for a response without a request, and `http.routeValues` no longer panics for a path that is shorter than its pattern.
- Expressions can be parsed at the same time without a data race.
- Equality, `in` and parsing are faster.
