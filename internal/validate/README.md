# validate

*In Symfony: the Validator component.*

This package validates input and returns a message for each invalid field.

```go
v := validate.New()
v.Text("title", &in.Title, validate.Required, validate.Max(120))
v.Text("priority", &in.Priority, validate.Required, validate.OneOf(Priorities...))
if err := v.Err(); err != nil {
	return err // 422, with a message under each field
}
```

| Symfony | Equivalent |
|---|---|
| `NotBlank` | `Required` |
| `Length` | `Min`, `Max` |
| `Email`, `Choice`, `Regex` | `Email`, `OneOf`, `Matches` |
| `GreaterThanOrEqual`, `LessThanOrEqual` | `Least`, `Most`, or `v.Whole` for a whole number |
| `Date` | `Day`, and `DayOf` for its value |
| `Type('numeric')` | `Decimal`, and `DecimalOf` for its value |
| `NotNull` | `v.Given` |
| `Count` | `v.Count`, or `v.Counts` for a list with a `count:"1,4"` tag, which the React app also reads |
| `Valid`, on a collection | `v.At("items.2")` |
| `Callback` | an `if` statement and `v.Add(field, message)` |

A rule is a function that takes the text and returns a message, or `""` if the text is valid. **A custom rule** is written in
the same way:

```go
func Even(value string) string {
	if n, err := strconv.Atoi(value); err != nil || n%2 != 0 {
		return "Give an even number."
	}
	return ""
}
```

`Text` also removes spaces from the start and end of a value, so it is not suitable for passwords.
