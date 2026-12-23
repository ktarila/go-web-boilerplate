# validate

*In Symfony: the Validator component.*

Checks what people type, and gathers a message for every field that is wrong.

```go
v := validate.New()
v.Text("title", &in.Title, validate.Required, validate.Max(120))
v.Text("priority", &in.Priority, validate.Required, validate.OneOf(Priorities...))
if err := v.Err(); err != nil {
	return err // 422, with a message under each field
}
```

| Symfony | Here |
|---|---|
| `NotBlank` | `Required` |
| `Length` | `Min`, `Max` |
| `Email`, `Choice`, `Regex` | `Email`, `OneOf`, `Matches` |
| `Count` | `v.Count` |
| `Valid`, on a collection | `v.At("items.2")` |
| `Callback` | an `if`, and `v.Add(field, message)` |

A rule is a function from the text to what is wrong with it, or `""`. **Writing
your own** is writing a function:

```go
func Even(value string) string {
	if n, err := strconv.Atoi(value); err != nil || n%2 != 0 {
		return "Give an even number."
	}
	return ""
}
```

`Text` also trims what it is given, so do not use it for a password.
