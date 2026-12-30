# style

*In Symfony: the styles of the console's output formatter.*

This package adds colour and weight to text for a terminal. The [commands](../cli/README.md) use it, and so do the
questions that [`scaffold`](../scaffold/README.md) asks.

`Paint` is a boolean. When it is false, which is its zero value, each method returns the text unchanged:

```go
paint := style.Paint(true)
fmt.Println(paint.Green("✓"), paint.Bold("Saved"))
```

To add a style, add a method to `Paint`.
