package parser_test

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/ha1tch/sulpher/lexer"
	"github.com/ha1tch/sulpher/parser"
)

// parseLines parses each non-empty, non-comment line in a corpus file as an
// independent Cypher query. Lines starting with '//' are skipped. Blank lines
// are skipped. This allows corpus files to be self-documenting and to contain
// multiple independent queries per file.
func parseLines(content string) (passed, failed int, failures []string) {
	for i, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		l := lexer.New(line)
		p := parser.New(l)
		p.ParseQuery()
		if errs := p.Errors(); len(errs) > 0 {
			failed++
			failures = append(failures,
				strings.Repeat(" ", 4)+
					"line "+itoa(i+1)+": "+errs[0]+" in: "+truncate(line, 60))
		} else {
			passed++
		}
	}
	return
}

// TestCorpusIntegration runs the parser against every .cypher file in testdata.
// It parses each line as a standalone query and enforces a 95% pass rate overall.
func TestCorpusIntegration(t *testing.T) {
	corpusDir := "../testdata"

	files, err := filepath.Glob(filepath.Join(corpusDir, "*.cypher"))
	if err != nil {
		t.Fatalf("failed to glob corpus directory: %v", err)
	}
	if len(files) == 0 {
		t.Skip("no corpus files found in testdata/")
	}
	sort.Strings(files)

	var totalPassed, totalFailed int
	var allFailures []string

	for _, file := range files {
		name := filepath.Base(file)
		content, err := os.ReadFile(file)
		if err != nil {
			t.Errorf("failed to read %s: %v", name, err)
			totalFailed++
			continue
		}
		passed, failed, failures := parseLines(string(content))
		totalPassed += passed
		totalFailed += failed
		if len(failures) > 0 {
			allFailures = append(allFailures, name+":")
			allFailures = append(allFailures, failures...)
		}
	}

	total := totalPassed + totalFailed
	if total == 0 {
		t.Skip("no queries found in corpus")
	}
	passRate := float64(totalPassed) / float64(total) * 100

	t.Logf("Corpus Integration Results:")
	t.Logf("  Files  : %d", len(files))
	t.Logf("  Queries: %d", total)
	t.Logf("  Passed : %d (%.1f%%)", totalPassed, passRate)
	t.Logf("  Failed : %d", totalFailed)

	if len(allFailures) > 0 {
		t.Logf("  Failures:")
		for _, f := range allFailures {
			t.Logf("    %s", f)
		}
	}

	if passRate < 95.0 {
		t.Errorf("pass rate %.1f%% is below the 95%% threshold", passRate)
	}
}

// TestCorpusSamples runs one subtest per corpus file, allowing targeted
// investigation with -run TestCorpusSamples/015_union:
//
//	go test ./parser/... -run TestCorpusSamples/015_union -v
func TestCorpusSamples(t *testing.T) {
	// knownFailures lists files where we accept partial failure.
	// Each entry is a file basename; fix the underlying parser bug to remove it.
	knownFailures := map[string]bool{}

	corpusDir := "../testdata"

	files, err := filepath.Glob(filepath.Join(corpusDir, "*.cypher"))
	if err != nil {
		t.Fatalf("failed to glob corpus directory: %v", err)
	}
	if len(files) == 0 {
		t.Skip("no corpus files found in testdata/")
	}
	sort.Strings(files)

	for _, file := range files {
		name := filepath.Base(file)
		testName := strings.TrimSuffix(name, ".cypher")

		t.Run(testName, func(t *testing.T) {
			content, err := os.ReadFile(file)
			if err != nil {
				t.Fatalf("failed to read file: %v", err)
			}

			passed, failed, failures := parseLines(string(content))
			total := passed + failed
			if total == 0 {
				t.Skip("no queries in file")
			}

			passRate := float64(passed) / float64(total) * 100
			t.Logf("%d/%d passed (%.0f%%)", passed, total, passRate)

			if failed > 0 {
				for _, f := range failures {
					t.Logf("  FAIL %s", f)
				}
				if knownFailures[name] {
					t.Skipf("known failure: %d queries failing", failed)
				}
				t.Errorf("%d queries failed to parse", failed)
			}
		})
	}
}

// ── helpers ──────────────────────────────────────────────────────────────────

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	buf := [20]byte{}
	pos := len(buf)
	for n > 0 {
		pos--
		buf[pos] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[pos:])
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}
