package parser

import (
	"reflect"
	"testing"

	"github.com/NesANTIME/ychlang/lexer"
)

func parseSource(t *testing.T, src string) (*Recipe, error) {
	t.Helper()
	l := lexer.New(src)
	p, err := New(l)
	if err != nil {
		return nil, err
	}
	return p.Parse()
}

func TestParseFullRecipe(t *testing.T) {
	src := `
# Ejemplo de receta
metadata {
    author: "NesANTIME"
    name: "Metasplotable3"
}

declarative [
    ssh
    vsfpd
]

ssh.download("https://localhost.net")
vsfpd.download("https://localhost.com")

ssh.config {
    port: 22
    script: "ssh.py"
}

vsfpd.config {
    port: 3333
    script: "vsfpd.sh"
}`

	got, err := parseSource(t, src)
	if err != nil {
		t.Fatalf("Parse() unexpected error: %v", err)
	}

	want := &Recipe{
		Metadata: &Metadata{
			Author: "NesANTIME",
			Name:   "Metasplotable3",
		},
		Services: []string{"ssh", "vsfpd"},
		Instructions: []Instruction{
			CallExpression{
				Service:  "ssh",
				Method:   "download",
				Argument: "https://localhost.net",
			},
			CallExpression{
				Service:  "vsfpd",
				Method:   "download",
				Argument: "https://localhost.com",
			},
			ConfigBlock{
				Service: "ssh",
				Properties: []Property{
					{Name: "port", Value: 22},
					{Name: "script", Value: "ssh.py"},
				},
			},
			ConfigBlock{
				Service: "vsfpd",
				Properties: []Property{
					{Name: "port", Value: 3333},
					{Name: "script", Value: "vsfpd.sh"},
				},
			},
		},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Parse() mismatch:\ngot:  %#v\nwant: %#v", got, want)
	}
}

func TestParseEmptyAndCommentsOnly(t *testing.T) {
	for _, src := range []string{"", "\n\n   \n# comment\n"} {
		got, err := parseSource(t, src)
		if err != nil {
			t.Fatalf("Parse(%q) unexpected error: %v", src, err)
		}
		if got.Metadata != nil || len(got.Services) != 0 || len(got.Instructions) != 0 {
			t.Fatalf("Parse(%q) expected empty recipe, got %#v", src, got)
		}
	}
}

func TestParseSingleLineBlocks(t *testing.T) {
	src := `metadata { author: "Alice" }
declarative [ ssh ]
ssh.config { port: 2222 }
`
	got, err := parseSource(t, src)
	if err != nil {
		t.Fatalf("Parse() unexpected error: %v", err)
	}

	if got.Metadata == nil || got.Metadata.Author != "Alice" {
		t.Fatalf("unexpected metadata: %#v", got.Metadata)
	}
	if !reflect.DeepEqual(got.Services, []string{"ssh"}) {
		t.Fatalf("unexpected services: %#v", got.Services)
	}
	wantInstr := []Instruction{
		ConfigBlock{
			Service:    "ssh",
			Properties: []Property{{Name: "port", Value: 2222}},
		},
	}
	if !reflect.DeepEqual(got.Instructions, wantInstr) {
		t.Fatalf("unexpected instructions: %#v", got.Instructions)
	}
}

func TestParseErrors(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{
			name: "duplicate metadata",
			src:  "metadata { author: \"a\" }\nmetadata { name: \"b\" }\n",
		},
		{
			name: "unknown metadata key",
			src:  "metadata { version: \"1.0\" }\n",
		},
		{
			name: "non-string metadata value",
			src:  "metadata { author: 123 }\n",
		},
		{
			name: "unexpected top-level token",
			src:  "\"hello\"\n",
		},
		{
			name: "missing paren or brace after service method",
			src:  "ssh.download\n",
		},
		{
			name: "unknown block method",
			src:  "ssh.setup { port: 22 }\n",
		},
		{
			name: "unclosed brace in config",
			src:  "ssh.config {\n port: 22\n",
		},
		{
			name: "unclosed bracket in declarative",
			src:  "declarative [\n ssh\n",
		},
		{
			name: "invalid property value",
			src:  "ssh.config {\n port: true\n}\n",
		},
		{
			name: "statements without newline separator",
			src:  "ssh.download(\"a\") vsfpd.download(\"b\")\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := parseSource(t, tc.src); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}
