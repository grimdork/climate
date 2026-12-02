package fx_test

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/grimdork/climate/fx"
)

type stringy struct{}

func (stringy) String() string { return "stringy" }

type sample struct {
	Name  string
	Count int
}

func TestSprintPlaceholders(t *testing.T) {
	got := fx.Sprint("Hello, {}!", "Boss")
	if got != "Hello, Boss!" {
		t.Fatalf("expected placeholder replacement, got %q", got)
	}

	got = fx.Sprint("{}", "one", "two")
	if got != "one two" {
		t.Fatalf("expected extra args to be appended, got %q", got)
	}

	got = fx.Sprint("{} {}", "one")
	if got != "one {}" {
		t.Fatalf("expected missing args to leave placeholder intact, got %q", got)
	}
}

func TestStringerAndErrorSupport(t *testing.T) {
	got := fx.Sprint("{} {}", stringy{}, errors.New("bad"))
	if got != "stringy bad" {
		t.Fatalf("expected Stringer and error output, got %q", got)
	}
}

func TestRenderPlainAndNoColor(t *testing.T) {
	plain := fx.RenderPlain("{red}Error{@} {}", "boom")
	if plain != "Error boom" {
		t.Fatalf("expected ANSI-free output, got %q", plain)
	}

	old := os.Getenv("NO_COLOR")
	defer os.Setenv("NO_COLOR", old)
	os.Setenv("NO_COLOR", "1")

	got := fx.Render("{green}OK{@}")
	if got != "OK" {
		t.Fatalf("expected NO_COLOR to suppress ANSI, got %q", got)
	}

	// Empty NO_COLOR value should also suppress colours per no-color.org spec
	os.Setenv("NO_COLOR", "")
	got = fx.Render("{blue}empty{@}")
	if got != "empty" {
		t.Fatalf("expected empty NO_COLOR to suppress ANSI, got %q", got)
	}
}

func TestWriterVariants(t *testing.T) {
	var out bytes.Buffer
	fx.Fprint(&out, "{}", "alpha")
	fx.Fprintln(&out, "{}", "beta")
	fx.Flog(&out, "{red}{}{@}", "gamma")
	fx.Flogln(&out, "{blue}{}{@}", "delta")

	got := out.String()
	expected := "alphabeta\ngammadelta\n"
	if got != expected {
		t.Fatalf("expected %q, got %q", expected, got)
	}
}

func TestMapFormattingAndSorting(t *testing.T) {
	m := map[string]int{"b": 2, "a": 1}
	got := fx.RenderWithOptions(fx.Options{SortMaps: true}, "{}", m)
	if got != "{a=1, b=2}" {
		t.Fatalf("expected sorted map output, got %q", got)
	}

	m2 := map[int]string{2: "two", 1: "one"}
	got = fx.RenderWithOptions(fx.Options{SortMaps: true}, "{}", m2)
	if got != "{1=one, 2=two}" {
		t.Fatalf("expected sorted int-key map output, got %q", got)
	}
}

func TestUnsupportedStructFallback(t *testing.T) {
	got := fx.Sprint("{}", sample{Name: "serf", Count: 3})
	if got != "<unsupported>" {
		t.Fatalf("expected unsupported fallback, got %q", got)
	}
}

func TestTokenRegistry(t *testing.T) {
	fx.AddToken("greet", func(modifier string) (string, bool) {
		if modifier == "boss" {
			return "hello, Boss", true
		}
		if modifier == "" {
			return "hello", true
		}
		return "", false
	})
	defer fx.DeleteToken("greet")

	got := fx.Sprint("{greet} / {greet:boss} / {greet:nope}")
	if got != "hello / hello, Boss / {greet:nope}" {
		t.Fatalf("expected custom token output, got %q", got)
	}
}

func TestAliasRegistryAndConcurrency(t *testing.T) {
	fx.AddAlias("note", "magenta italic")
	defer fx.DeleteAlias("note")

	got := fx.RenderPlain("{note}memo{@}")
	if got != "memo" {
		t.Fatalf("expected alias to resolve, got %q", got)
	}

	// Alias with a modifier should still resolve (modifier is silently dropped)
	got = fx.RenderPlain("{note:important}memo{@}")
	if got != "memo" {
		t.Fatalf("expected alias with modifier to resolve, got %q", got)
	}

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fx.AddAlias("temp", "blue")
			_ = fx.Render("{temp}x{@}")
			fx.DeleteAlias("temp")
		}()
	}
	wg.Wait()
}

func TestSprintWithDelims(t *testing.T) {
	got := fx.SprintWithDelims("<", ">", "<red>Hello<@> <>", "world")
	if !strings.Contains(got, "Hello") || !strings.Contains(got, "world") {
		t.Fatalf("expected custom delimiters to work, got %q", got)
	}

	plain := fx.StripANSI(got)
	if plain != "Hello world" {
		t.Fatalf("expected custom-delimiter output to strip to plain text, got %q", plain)
	}
}

func TestSprintWithDelimsOptions(t *testing.T) {
	got := fx.SprintWithDelimsOptions(fx.Options{DisableColour: true}, "<", ">", "<red>Hello<@>")
	if got != "Hello" {
		t.Fatalf("expected plain text with DisableColour, got %q", got)
	}
}

func TestDisableColourOption(t *testing.T) {
	got := fx.RenderWithOptions(fx.Options{DisableColour: true}, "{red}warn{@}")
	if got != "warn" {
		t.Fatalf("expected DisableColour to suppress ANSI, got %q", got)
	}
}

func TestNewStyleTags(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"strikethrough", "{strike}x{@}", "x"},
		{"strikethrough full", "{strikethrough}x{@}", "x"},
		{"blink", "{blink}x{@}", "x"},
		{"fast blink", "{fast}x{@}", "x"},
		{"conceal", "{conceal}x{@}", "x"},
		{"concealed", "{concealed}x{@}", "x"},
		{"under shortcut", "{under}x{@}", "x"},
		{"grey foreground", "{grey}x{@}", "x"},
		{"gray foreground", "{gray}x{@}", "x"},
		{"bright grey foreground", "{brightgrey}x{@}", "x"},
		{"bright gray foreground", "{brightgray}x{@}", "x"},
		{"bggrey background", "{bggrey}x{@}", "x"},
		{"bggray background", "{bggray}x{@}", "x"},
		{"bgbrightgrey background", "{bgbrightgrey}x{@}", "x"},
		{"bgbrightgray background", "{bgbrightgray}x{@}", "x"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			plain := fx.RenderPlain(tc.input)
			if plain != tc.want {
				t.Fatalf("RenderPlain(%q) = %q, want %q", tc.input, plain, tc.want)
			}

			got := fx.RenderWithOptions(fx.Options{DisableColour: true}, tc.input)
			if got != tc.want {
				t.Fatalf("RenderWithOptions(DisableColour, %q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestExportedANSIConstants(t *testing.T) {
	if fx.Reset != "\x1b[0m" {
		t.Fatalf("Reset = %q, want %q", fx.Reset, "\x1b[0m")
	}
	if fx.Red != "\x1b[31m" {
		t.Fatalf("Red = %q, want %q", fx.Red, "\x1b[31m")
	}
	if fx.Grey != "\x1b[90m" {
		t.Fatalf("Grey = %q, want %q", fx.Grey, "\x1b[90m")
	}
	if fx.BGGrey != "\x1b[100m" {
		t.Fatalf("BGGrey = %q, want %q", fx.BGGrey, "\x1b[100m")
	}
	if fx.BrightRed != "\x1b[91m" {
		t.Fatalf("BrightRed = %q, want %q", fx.BrightRed, "\x1b[91m")
	}
	if fx.BGBrightRed != "\x1b[101m" {
		t.Fatalf("BGBrightRed = %q, want %q", fx.BGBrightRed, "\x1b[101m")
	}
	if fx.Strikethrough != "\x1b[9m" {
		t.Fatalf("Strikethrough = %q, want %q", fx.Strikethrough, "\x1b[9m")
	}
	if fx.FastBlink != "\x1b[6m" {
		t.Fatalf("FastBlink = %q, want %q", fx.FastBlink, "\x1b[6m")
	}
}

func TestFormatSpec(t *testing.T) {
	tests := []struct {
		name string
		fmt  string
		args []any
		want string
	}{
		{"hex", "{:x}", []any{255}, "ff"},
		{"hex upper", "{:X}", []any{255}, "FF"},
		{"binary", "{:b}", []any{42}, "101010"},
		{"octal", "{:o}", []any{42}, "52"},
		{"precision float", "{:.2f}", []any{3.14159}, "3.14"},
		{"width+precision", "{:10.3f}", []any{3.14}, "     3.140"},
		{"zero-padded int", "{:09d}", []any{42}, "000000042"},
		{"sign always", "{:+d}", []any{42}, "+42"},
		{"sign negative", "{:+d}", []any{-5}, "-5"},
		{"string width", "{:10s}", []any{"hi"}, "        hi"},
		{"string left-align", "{:-10s}", []any{"hi"}, "hi        "},
		{"quoted string", "{:q}", []any{"hello"}, `"hello"`},
		{"unicode char", "{:c}", []any{65}, "A"},
		{"bool", "{:t}", []any{true}, "true"},
		{"struct with fields", "{:+v}", []any{struct{ A int }{42}}, "{A:42}"},
		{"go syntax", "{:#v}", []any{struct{ A int }{42}}, "struct { A int }{A:42}"},
		{"type name", "{:T}", []any{42}, "int"},
		{"pointer", "{:p}", []any{&struct{}{}}, ""},
		{"empty spec", "{:}", []any{42}, "42"},
		{"missing arg", "{:x}", []any{}, "{:x}"},
		{"combined with colour", "{:x} {red}{:d}{@}", []any{255, 42}, "ff 42"},
		{"bad spec", "{:%bad}", []any{42}, "%bad%!(EXTRA int=42)"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := fx.Render(tc.fmt, tc.args...)
			if tc.name == "pointer" {
				if !strings.Contains(got, "0x") {
					t.Fatalf("Render(%q) = %q, want containing 0x", tc.fmt, got)
				}
				return
			}
			if got != tc.want {
				t.Fatalf("Render(%q, %v) = %q, want %q", tc.fmt, tc.args, got, tc.want)
			}
		})
	}
}

func TestSprintWithUnicodeDelims(t *testing.T) {
	got := fx.SprintWithDelims("«", "»", "Hello «», escaped ««x»» and {:02d}", "world", 7)
	want := "Hello world, escaped «x» and {:02d} 7"
	if got != want {
		t.Fatalf("SprintWithDelims unicode = %q, want %q", got, want)
	}
	gotSpec := fx.SprintWithDelims("«", "»", "val=«:03d»", 7)
	if gotSpec != "val=007" {
		t.Fatalf("SprintWithDelims unicode spec = %q, want %q", gotSpec, "val=007")
	}
}
