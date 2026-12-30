package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConnectionRoundTrip(t *testing.T) {
	a := &App{}
	path := filepath.Join(t.TempDir(), ".env")
	c, err := a.LoadConnection(path)
	if err != nil || c.Scheme != "mysql" || c.Port != "3306" {
		t.Fatal(c, err)
	}
	c.Username = "user@corp"
	c.Password = "a#@%:$pass/ 空"
	c.Database = "测试库"
	c.Host = "::1"
	c.Query = "charset=utf8mb4&tls=true"
	if err = a.SaveConnection(path, c); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || !strings.HasPrefix(string(data), "TBLS_DSN=mysql://user%40corp:a%23%40%25%3A%24pass%2F") {
		t.Fatal(string(data), err)
	}
	if back, err := a.LoadConnection(path); err != nil || back != c {
		t.Fatal(back, err)
	}
	c.Port = "65536"
	if a.SaveConnection(path, c) == nil {
		t.Fatal("invalid port accepted")
	}
	if after, _ := os.ReadFile(path); string(after) != string(data) {
		t.Fatal("file changed on failure")
	}
	if a.SaveConnection(path, Connection{Raw: "json://test.json\nOTHER=1"}) == nil {
		t.Fatal("multiline DSN accepted")
	}
	if err = a.SaveConnection(path, Connection{Raw: "json://test.json"}); err != nil {
		t.Fatal(err)
	}
	if back, err := a.LoadConnection(path); err != nil || back.Raw != "json://test.json" {
		t.Fatal(back, err)
	}
}

func TestMySQLAlias(t *testing.T) {
	a := &App{}
	path := filepath.Join(t.TempDir(), ".env")
	const legacy = "my://user:p%40ss@localhost:3306/db?charset=utf8mb4"
	const want = "mysql://user:p%40ss@localhost:3306/db?charset=utf8mb4"
	if err := os.WriteFile(path, []byte("TBLS_DSN="+legacy), 0600); err != nil {
		t.Fatal(err)
	}
	form, err := a.LoadConnection(path)
	if err != nil || form.Host != "localhost" || form.Password != "p@ss" {
		t.Fatal(form, err)
	}
	for _, c := range []Connection{form, {Raw: legacy}, {Raw: want}} {
		if err := a.SaveConnection(path, c); err != nil {
			t.Fatal(err)
		}
		if got, err := connectionDSN(Settings{Env: path}); err != nil || got != want {
			t.Fatal(got, err)
		}
	}
}

func TestUpdateEnv(t *testing.T) {
	const dsn = "my://user:abc@localhost:3306/db"
	for _, sample := range []string{"\ufeff# intro\r\n export TBLS_DSN = 'old'  # keep\r\nOTHER=whatever\r\n", "A=1\nTBLS_DSN=old", "TBLS_DSN=\"old\"\n", "TBLS_DSN=old # keep\n"} {
		got, err := updateEnv(sample, dsn)
		if err != nil || got != strings.Replace(sample, "old", dsn, 1) || parseDSN([]byte(got)) != dsn {
			t.Fatal(got, err)
		}
	}
	if got, err := updateEnv("A=1\r\nB=2", dsn); err != nil || got != "A=1\r\nB=2\r\nTBLS_DSN="+dsn+"\r\n" {
		t.Fatal(got, err)
	}
	if _, err := updateEnv("TBLS_DSN=1\nTBLS_DSN=2", dsn); err == nil {
		t.Fatal("duplicate keys accepted")
	}
}
