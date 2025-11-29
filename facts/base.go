package facts

// Fact is implemented by providers.
type Fact interface {
    // Name returns the key under which the fact will be published.
    Name() string
    // Collect returns the fact value (serializable) and optionally an error.
    Collect() (interface{}, error)
}

