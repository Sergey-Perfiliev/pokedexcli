package main

import (
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "",
			expected: []string{},
		},
		{
			input:    " \t\n ",
			expected: []string{},
		},
		{
			input:    "\tinspect\t  PIDGEY\n",
			expected: []string{"inspect", "pidgey"},
		},
		{
			input:    " hello world ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "hi John",
			expected: []string{"hi", "john"},
		},
		{
			input:    "Charmander Bulbasaur PIKACHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
	}

	for i, c := range cases {
		got := cleanInput(c.input)

		if len(got) != len(c.expected) {
			t.Fatalf("test %d expected: %v, got %v", i+1, c.expected, got)
		}

		for j := range got {
			word := got[j]
			expectedWord := c.expected[j]

			if word != expectedWord {
				t.Fatalf("test %d words not match", i+1)
			}
		}
	}
}

func TestRepl(t *testing.T) {
	cases := []struct {
		name         string
		input        string
		wantCalls    []string
		wantMessages []string
		wantExit     bool
	}{
		{
			name:  "blank input",
			input: " \t\n\n",
		},
		{
			name:         "unknown command does not stop repl",
			input:        "unknown\npokedex\n",
			wantCalls:    []string{"pokedex"},
			wantMessages: []string{"command not found!"},
		},
		{
			name:         "missing argument does not call handler",
			input:        "inspect\npokedex\n",
			wantCalls:    []string{"pokedex"},
			wantMessages: []string{"usage: inspect <pokemon>"},
		},
		{
			name:         "extra arguments do not call handlers",
			input:        "pokedex extra\ninspect pidgey extra\n",
			wantMessages: []string{"usage: pokedex", "usage: inspect <pokemon>"},
		},
		{
			name:      "normalizes input and passes argument",
			input:     "  InSpEcT\t PiDgEy  \n",
			wantCalls: []string{"inspect:pidgey"},
		},
		{
			name:         "handler error is printed and repl continues",
			input:        "fail\npokedex\n",
			wantCalls:    []string{"fail", "pokedex"},
			wantMessages: []string{"error while executing the command: test command failed"},
		},
		{
			name:         "exit stops subsequent commands",
			input:        "exit\npokedex\n",
			wantMessages: []string{"Closing the Pokedex... Goodbye!"},
			wantExit:     true,
		},
		{
			name:      "eof ends repl",
			input:     "pokedex\n",
			wantCalls: []string{"pokedex"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			cfg := &config{commands: map[string]cliCommand{
				"inspect": {
					argument: "pokemon",
					callback: func(_ *config, param string) error {
						calls = append(calls, "inspect:"+param)
						return nil
					},
				},
				"pokedex": {callback: func(_ *config, _ string) error {
					calls = append(calls, "pokedex")
					return nil
				}},
				"fail": {callback: func(_ *config, _ string) error {
					calls = append(calls, "fail")
					return errors.New("test command failed")
				}},
				"exit": {callback: commandExit},
			}}
			output := runReplInput(t, cfg, tc.input)
			if !slices.Equal(calls, tc.wantCalls) {
				t.Errorf("handler calls = %v, want %v", calls, tc.wantCalls)
			}
			for _, message := range tc.wantMessages {
				if !strings.Contains(output, message) {
					t.Errorf("output %q does not contain %q", output, message)
				}
			}
			if cfg.exitRequested != tc.wantExit {
				t.Errorf("exit requested = %v, want %v", cfg.exitRequested, tc.wantExit)
			}
		})
	}
}

// Tests that replace os.Stdin/os.Stdout must run sequentially.
func runReplInput(t *testing.T, cfg *config, input string) string {
	t.Helper()
	file, err := os.CreateTemp(t.TempDir(), "stdin")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err := file.WriteString(input); err != nil {
		t.Fatal(err)
	}
	if _, err := file.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	original := os.Stdin
	os.Stdin = file
	defer func() { os.Stdin = original }()
	return captureOutput(t, func() { startRepl(cfg) })
}
