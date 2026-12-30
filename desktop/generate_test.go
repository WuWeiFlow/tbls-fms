package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerate(t *testing.T) {
	exe := os.Getenv("FMS_TEST_EXE")
	if exe == "" {
		t.Skip("set FMS_TEST_EXE to the combined executable")
	}
	dir := t.TempDir()
	s := Settings{Env: filepath.Join(dir, ".env"), Config: filepath.Join(dir, ".tbls.yml"), Docs: true, Excel: true}
	for src, dest := range map[string]string{"../testdata/testdb.json": filepath.Join(dir, "test.json"), "../deploy/tbls.example.yml": s.Config} {
		data, e := os.ReadFile(src)
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(dest, data, 0600); e != nil {
			t.Fatal(e)
		}
	}
	os.WriteFile(s.Env, []byte("TBLS_DSN=json://test.json"), 0600)
	s = (&App{}).Inspect(s).Settings
	run := func(check bool) error {
		return generate(context.Background(), exe, s, check, func(v string) {
			if strings.Contains(v, "json://") {
				t.Error("DSN in logs")
			}
		})
	}
	for _, check := range []bool{true, false} {
		if e := run(check); e != nil {
			t.Fatal(e)
		}
	}
	for _, name := range []string{"README.md", "schema.svg", "schema-compact.svg", "schema.json", "schema.xlsx"} {
		if st, e := os.Stat(filepath.Join(s.Output, name)); e != nil || st.Size() == 0 {
			t.Fatal(name, e)
		}
	}
	s.ER = false
	s.Fresh = true
	if e := run(false); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(filepath.Join(s.Output, "schema.svg")); !os.IsNotExist(e) {
		t.Fatal("unexpected svg")
	}
	os.WriteFile(s.Env, []byte("TBLS_DSN=json://missing.json"), 0600)
	if run(true) == nil {
		t.Fatal("used cached schema")
	}
	s.draftDSN = "json://test.json"
	if err := run(true); err != nil {
		t.Fatal(err)
	}
	s.draftDSN = ""
	if data, err := os.ReadFile(s.Env); err != nil || string(data) != "TBLS_DSN=json://missing.json" {
		t.Fatal("testing a draft changed the saved connection")
	}
	s.Docs = false
	if run(false) == nil {
		t.Fatal("used stale schema for Excel")
	}
}

func TestPortable(t *testing.T) {
	exe := os.Getenv("FMS_TEST_EXE")
	if exe == "" {
		t.Skip("set FMS_TEST_EXE to the combined executable")
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "Portable.exe")
	for src, dst := range map[string]string{exe: bin, "../deploy/tbls.example.yml": filepath.Join(dir, ".tbls.yml")} {
		data, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, data, 0700); err != nil {
			t.Fatal(err)
		}
	}
	sample, err := filepath.Abs("../testdata/testdb.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("TBLS_DSN=json://"+filepath.ToSlash(sample)), 0600); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) (string, error) {
		c := exec.Command(bin, args...)
		c.Dir = dir
		c.Env = append(os.Environ(), "TBLS_DSN=", "TBLS_DOC_PATH=")
		output, e := c.CombinedOutput()
		return string(output), e
	}
	for _, args := range [][]string{{"--help"}, {"version"}, {"doc", "--force"}} {
		if output, err := run(args...); err != nil || len(output) == 0 {
			t.Fatalf("%v %v %s", args, err, output)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "docs", "database", "schema-compact.svg")); err != nil {
		t.Fatal(err)
	}
	if _, err := run("doc", "--config", "missing.yml"); err == nil {
		t.Fatal("invalid config returned success")
	}
}
