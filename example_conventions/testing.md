# Testing Conventions

Unit tests for the same function **must be combined into a table/array of test cases** — one `for _, tc := range tests` loop, not multiple `TestFoo_caseX` functions.

```go
func TestFoo(t *testing.T) {
    tests := []struct {
        name  string
        input string
        want  string
    }{
        {"case a", "a", "A"},
        {"case b", "b", "B"},
    }
    for _, tc := range tests {
        t.Run(tc.name, func(t *testing.T) {
            got := Foo(tc.input)
            assert.Equal(t, tc.want, got)
        })
    }
}
```
