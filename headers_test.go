// SPDX-License-Identifier: MIT

package selects_test

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const spdx = "SPDX-License-Identifier: MIT"

// TestEveryGoFileCarriesTheHeader: the licence is stated per file, not only in LICENSE,
// because a widget copied into a vendor tree travels without its repository.
func TestEveryGoFileCarriesTheHeader(t *testing.T) {
	var missing []string
	err := filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close() //nolint:errcheck
		sc := bufio.NewScanner(f)
		for i := 0; sc.Scan() && i < 5; i++ {
			if strings.Contains(sc.Text(), spdx) {
				return nil
			}
		}
		missing = append(missing, path)
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	if len(missing) > 0 {
		t.Errorf("%d file(s) without the %s header:\n  %s", len(missing), spdx,
			strings.Join(missing, "\n  "))
	}
}

// TestLicenseFileIsPresent: the headers point at MIT, so the text must ship too.
func TestLicenseFileIsPresent(t *testing.T) {
	b, err := os.ReadFile("LICENSE")
	if err != nil {
		t.Fatal("LICENSE missing: the tree claims MIT but does not ship the text")
	}
	if !strings.Contains(string(b), "MIT License") {
		t.Error("LICENSE does not contain the MIT text")
	}
}
