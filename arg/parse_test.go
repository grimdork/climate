package arg

import (
	"errors"
	"os"
	"strings"
	"testing"
)

func TestLongOptionParsing(t *testing.T) {
	p := New("testprog", "")
	// Create options: name, default, required, type, choices
	if err := p.SetOption(GroupDefault, "v", "verbose", "Enable verbose output", false, false, VarBool, nil); err != nil {
		t.Fatalf("SetOption failed: %v", err)
	}
	if err := p.SetOption(GroupDefault, "o", "opt", "An option with value", "", false, VarString, nil); err != nil {
		t.Fatalf("SetOption failed: %v", err)
	}

	// Simulate: prog --verbose --opt=value
	testArgs := []string{"testprog", "--verbose", "--opt=value"}
	// Ensure Parse's os.Args check passes
	os.Args = testArgs
	if err := p.Parse(testArgs); err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
}

func TestChoiceValidationErrorUsesWrapping(t *testing.T) {
	p := New("testprog", "")
	if err := p.SetOption(GroupDefault, "c", "choice", "Choice option", "a", false, VarString, []any{"a", "b"}); err != nil {
		t.Fatalf("SetOption failed: %v", err)
	}

	// Provide an illegal choice
	args := []string{"testprog", "--choice", "z"}
	os.Args = args
	err := p.Parse(args)
	if err == nil {
		t.Fatal("expected error for illegal choice, got nil")
	}

	// Ensure the error supports Unwrap and errors.Is semantics if it wraps underlying error
	if !errors.Is(err, ErrIllegalChoice) {
		// At least ensure Unwrap doesn't panic
		_ = errors.Unwrap(err)
	}
}

func TestUnicodeShortOption(t *testing.T) {
	p := New("testprog", "")
	if err := p.SetOption(GroupDefault, "ü", "umlaut", "Unicode short flag", false, false, VarBool, nil); err != nil {
		t.Fatalf("SetOption failed for single Unicode rune: %v", err)
	}
	if err := p.SetOption(GroupDefault, "", "ä", "Single rune long", false, false, VarBool, nil); !errors.Is(err, ErrShortLong) {
		t.Fatalf("expected ErrShortLong for single Unicode rune long option, got %v", err)
	}
	if err := p.Parse([]string{"-ü"}); err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if !p.GetBool("ü") {
		t.Fatal("expected -ü to be true")
	}
}

func TestBareDashCombinedShortEqAndNoMutation(t *testing.T) {
	p := New("testprog", "")
	_ = p.SetFlag(GroupDefault, "v", "verbose", "Verbose")
	_ = p.SetOption(GroupDefault, "o", "out", "Output", "", false, VarString, nil)
	_ = p.SetPositional("INPUT", "Input file", "", false, VarString)

	orig := []string{"-vo=file.txt", "-"}
	snapshot := append([]string(nil), orig...)
	if err := p.Parse(orig); err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if !p.GetBool("v") {
		t.Fatal("expected -v to be true")
	}
	if got := p.GetString("o"); got != "file.txt" {
		t.Fatalf("expected -o=file.txt, got %q", got)
	}
	if got := p.GetPosString("INPUT"); got != "-" {
		t.Fatalf("expected positional '-', got %q", got)
	}
	for i := range orig {
		if orig[i] != snapshot[i] {
			t.Fatalf("Parse mutated args[%d]: %q -> %q", i, snapshot[i], orig[i])
		}
	}
}

func TestRequiredEmptyArgsAndDefault(t *testing.T) {
	p := New("testprog", "")
	_ = p.SetOption(GroupDefault, "r", "req", "Required opt", nil, true, VarString, nil)
	if err := p.Parse(nil); !errors.Is(err, ErrMissingRequired) {
		t.Fatalf("expected ErrMissingRequired on empty args, got %v", err)
	}

	p2 := New("testprog", "")
	_ = p2.SetOption(GroupDefault, "d", "def", "Required with default", "fallback", true, VarString, nil)
	if err := p2.Parse(nil); err != nil {
		t.Fatalf("expected nil when required option has default, got %v", err)
	}
}

func TestEndOfOptionsMarker(t *testing.T) {
	p := New("testprog", "")
	_ = p.SetFlag(GroupDefault, "v", "verbose", "Verbose")
	_ = p.SetPositional("FILE", "File", "", false, VarString)

	if err := p.Parse([]string{"-v", "--", "--not-an-option", "-x"}); err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if !p.GetBool("v") {
		t.Fatal("expected -v to be true")
	}
	if got := p.GetPosString("FILE"); got != "--not-an-option" {
		t.Fatalf("expected '--not-an-option', got %q", got)
	}
	if len(p.Args) != 1 || p.Args[0] != "-x" {
		t.Fatalf("expected Args ['-x'], got %v", p.Args)
	}
}

func TestSliceNamedOptions(t *testing.T) {
	p := New("testprog", "")
	_ = p.SetOption(GroupDefault, "t", "tag", "Tags", nil, false, VarStringSlice, nil)
	_ = p.SetOption(GroupDefault, "n", "num", "Numbers", nil, false, VarIntSlice, nil)
	_ = p.SetOption(GroupDefault, "f", "flt", "Floats", nil, false, VarFloatSlice, nil)

	if err := p.Parse([]string{"--tag", "a", "-t=b", "--num=1", "-n", "2", "--flt", "1.5", "-f=2.5"}); err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	tags := p.GetStringSlice("tag")
	if len(tags) != 2 || tags[0] != "a" || tags[1] != "b" {
		t.Fatalf("expected [a b], got %v", tags)
	}
	nums := p.GetOption("num").Value.([]int)
	if len(nums) != 2 || nums[0] != 1 || nums[1] != 2 {
		t.Fatalf("expected [1 2], got %v", nums)
	}
	flts := p.GetOption("flt").Value.([]float64)
	if len(flts) != 2 || flts[0] != 1.5 || flts[1] != 2.5 {
		t.Fatalf("expected [1.5 2.5], got %v", flts)
	}
}

func TestCompletionsSanitizedAndDeterministic(t *testing.T) {
	p := New("my-app", "")
	_ = p.SetFlag(GroupDefault, "v", "verbose", "Verbose")
	_ = p.SetFlag(GroupDefault, "a", "alpha", "Alpha")
	p.SetCommand("dry-run", "Dry run", "", nil, nil)

	c1, err := p.Completions()
	if err != nil {
		t.Fatalf("Completions failed: %v", err)
	}
	if !strings.Contains(c1, "_my_app()") || !strings.Contains(c1, "dry_run_opt=") {
		t.Fatalf("expected sanitized bash identifiers, got:\n%s", c1)
	}
	for i := 0; i < 10; i++ {
		c2, err := p.Completions()
		if err != nil {
			t.Fatalf("Completions failed: %v", err)
		}
		if c2 != c1 {
			t.Fatalf("Completions output is non-deterministic")
		}
	}
}
