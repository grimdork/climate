package str

import (
	"strconv"
	"strings"
	"sync"
)

// Stringer wraps strings.Builder with thread-safe varargs-based write methods.
type Stringer struct {
	mu         sync.RWMutex
	b          strings.Builder
	sliceComma bool
	mapComma   bool
	comma      byte
	equals     byte
}

// NewStringer returns a new Stringer with the default settings.
// - Comma separator ","
// - Equals symbol "="
func NewStringer() *Stringer {
	s := Stringer{
		comma:  ',',
		equals: '=',
	}
	return &s
}

// String returns the accumulated string. Thread-safe.
func (s *Stringer) String() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.b.String()
}

// Len returns the number of accumulated bytes. Thread-safe.
func (s *Stringer) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.b.Len()
}

// Cap returns the capacity of the builder's underlying byte slice. Thread-safe.
func (s *Stringer) Cap() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.b.Cap()
}

// Reset resets the builder to be empty. Thread-safe.
func (s *Stringer) Reset() {
	s.mu.Lock()
	s.b.Reset()
	s.mu.Unlock()
}

// Grow grows the builder's capacity, if necessary, to guarantee space for another n bytes. Thread-safe.
func (s *Stringer) Grow(n int) {
	s.mu.Lock()
	s.b.Grow(n)
	s.mu.Unlock()
}

// Write appends the contents of p to the builder's buffer. Thread-safe.
func (s *Stringer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

// WriteByte appends the byte c to the builder's buffer. Thread-safe.
func (s *Stringer) WriteByte(c byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.WriteByte(c)
}

// WriteRune appends the UTF-8 encoding of Unicode code point r to the builder's buffer. Thread-safe.
func (s *Stringer) WriteRune(r rune) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.WriteRune(r)
}

// WriteString appends the contents of str to the builder's buffer. Thread-safe.
func (s *Stringer) WriteString(str string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.WriteString(str)
}

// SetSliceComma enables adding a comma between elements in supplied slices.
func (s *Stringer) SetSliceComma(b bool) *Stringer {
	s.mu.Lock()
	s.sliceComma = b
	s.mu.Unlock()
	return s
}

// SetMapComma enables adding a comma between elements in supplied maps.
func (s *Stringer) SetMapComma(b bool) *Stringer {
	s.mu.Lock()
	s.mapComma = b
	s.mu.Unlock()
	return s
}

// SetComma sets the symbol to use for joining slices and map k-v pairs.
func (s *Stringer) SetComma(c byte) *Stringer {
	s.mu.Lock()
	s.comma = c
	s.mu.Unlock()
	return s
}

// SetEquals sets the symbol to join keys and values in maps.
func (s *Stringer) SetEquals(e byte) *Stringer {
	s.mu.Lock()
	s.equals = e
	s.mu.Unlock()
	return s
}

// WriteStrings writes any number of strings in one go.
func (s *Stringer) WriteStrings(v ...string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var err error
	var size, c int

	for _, x := range v {
		c, err = s.b.WriteString(x)
		if err != nil {
			return size, err
		}
		size += c
	}
	return size, nil
}

// WriteI writes any number of different types at once.
// Special notes:
// Integers - int and int64 are the only approved types, and untyped whole numbers will be parsed as int
// Floating point numbers - all numbers with a decimal point are interpreted as float64, with the fewest necessary decimal places
// Maps & slices - commas are not on by default, and maps will have "=" between each key-value pair
func (s *Stringer) WriteI(v ...any) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var err error
	var size, c int

	for _, x := range v {
		c, err = s.writeX(x)
		size += c
		if err != nil {
			return size, err
		}
	}
	return size, nil
}

// writeX handles concrete types without reflect.
func (s *Stringer) writeX(x any) (int, error) {
	switch v := x.(type) {
	case bool:
		if v {
			return s.b.WriteString("true")
		}
		return s.b.WriteString("false")

	case string:
		return s.b.WriteString(v)

	case int:
		return s.b.WriteString(strconv.FormatInt(int64(v), 10))
	case int8:
		return s.b.WriteString(strconv.FormatInt(int64(v), 10))
	case int16:
		return s.b.WriteString(strconv.FormatInt(int64(v), 10))
	case int32:
		return s.b.WriteString(strconv.FormatInt(int64(v), 10))
	case int64:
		return s.b.WriteString(strconv.FormatInt(v, 10))

	case uint:
		return s.b.WriteString(strconv.FormatUint(uint64(v), 10))
	case uint8:
		return s.b.WriteString(strconv.FormatUint(uint64(v), 10))
	case uint16:
		return s.b.WriteString(strconv.FormatUint(uint64(v), 10))
	case uint32:
		return s.b.WriteString(strconv.FormatUint(uint64(v), 10))
	case uint64:
		return s.b.WriteString(strconv.FormatUint(v, 10))
	case uintptr:
		return s.b.WriteString(strconv.FormatUint(uint64(v), 10))

	case float32:
		return s.b.WriteString(strconv.FormatFloat(float64(v), 'f', -1, 32))
	case float64:
		return s.b.WriteString(strconv.FormatFloat(v, 'f', -1, 64))

	case []byte:
		return s.b.WriteString(string(v))
	case []bool:
		return s.writeSlice(len(v), func(i int) any { return v[i] })
	case []string:
		return s.writeSlice(len(v), func(i int) any { return v[i] })
	case []int:
		return s.writeSlice(len(v), func(i int) any { return v[i] })
	case []int8:
		return s.writeSlice(len(v), func(i int) any { return v[i] })
	case []int16:
		return s.writeSlice(len(v), func(i int) any { return v[i] })
	case []int32:
		return s.writeSlice(len(v), func(i int) any { return v[i] })
	case []int64:
		return s.writeSlice(len(v), func(i int) any { return v[i] })
	case []uint:
		return s.writeSlice(len(v), func(i int) any { return v[i] })
	case []uint16:
		return s.writeSlice(len(v), func(i int) any { return v[i] })
	case []uint32:
		return s.writeSlice(len(v), func(i int) any { return v[i] })
	case []uint64:
		return s.writeSlice(len(v), func(i int) any { return v[i] })
	case []float32:
		return s.writeSlice(len(v), func(i int) any { return v[i] })
	case []float64:
		return s.writeSlice(len(v), func(i int) any { return v[i] })
	case []any:
		return s.writeSlice(len(v), func(i int) any { return v[i] })

	case map[string]string:
		return s.writeMap(len(v), mapIter(v))
	case map[string]int:
		return s.writeMap(len(v), mapIter(v))
	case map[string]any:
		return s.writeMap(len(v), mapIter(v))
	case map[int]string:
		return s.writeMap(len(v), mapIter(v))
	case map[int]int:
		return s.writeMap(len(v), mapIter(v))
	case map[int]any:
		return s.writeMap(len(v), mapIter(v))

	default:
		return 0, nil
	}
}

func (s *Stringer) writeSlice(length int, get func(int) any) (int, error) {
	var size, c int
	var err error
	for i := 0; i < length; i++ {
		c, err = s.writeX(get(i))
		if err != nil {
			return size, err
		}
		size += c
		if s.sliceComma && i < length-1 {
			err = s.b.WriteByte(s.comma)
			if err != nil {
				return size, err
			}
			size++
		}
	}
	return size, nil
}

type mapEntry struct {
	key, val any
}

func mapIter[K comparable, V any](m map[K]V) []mapEntry {
	entries := make([]mapEntry, 0, len(m))
	for k, v := range m {
		entries = append(entries, mapEntry{k, v})
	}
	return entries
}

func (s *Stringer) writeMap(length int, entries []mapEntry) (int, error) {
	var size, c int
	var err error
	for i, e := range entries {
		c, err = s.writeX(e.key)
		if err != nil {
			return size, err
		}
		size += c

		err = s.b.WriteByte(s.equals)
		if err != nil {
			return size, err
		}
		size++

		c, err = s.writeX(e.val)
		if err != nil {
			return size, err
		}
		size += c

		if s.mapComma && i < length-1 {
			err = s.b.WriteByte(s.comma)
			if err != nil {
				return size, err
			}
			size++
		}
	}
	return size, nil
}

// BoolFromString parses a common boolean string and returns the value and
// whether the string was recognised. Truthy: true, yes, on, 1, t, enabled.
// Falsy: false, no, off, 0, f.
func BoolFromString(s string) (bool, bool) {
	switch strings.ToLower(s) {
	case "true", "yes", "on", "1", "t", "enabled":
		return true, true
	case "false", "no", "off", "0", "f":
		return false, true
	}
	return false, false
}

// NormaliseNumeric prepares a number string for parsing by removing underscores
// and converting a single comma to a decimal dot when no dot is present.
func NormaliseNumeric(raw string) string {
	r := strings.TrimSpace(raw)
	r = strings.ReplaceAll(r, "_", "")
	if strings.Contains(r, ",") && !strings.Contains(r, ".") {
		r = strings.ReplaceAll(r, ",", ".")
	}
	return r
}
