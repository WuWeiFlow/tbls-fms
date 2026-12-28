package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"gopkg.in/yaml.v3"
)

type Settings struct {
	Env     string `json:"env"`
	Config  string `json:"config"`
	Output  string `json:"output"`
	Docs    bool   `json:"docs"`
	Excel   bool   `json:"excel"`
	ER      bool   `json:"er"`
	Compact bool   `json:"compact"`
	Modules bool   `json:"modules"`
	Fresh   bool   `json:"fresh"`
}
type Info struct {
	Settings
	Target string `json:"target"`
	Issue  string `json:"issue"`
}

func section(m map[string]any, key string) map[string]any {
	v, ok := m[key].(map[string]any)
	if !ok {
		v = map[string]any{}
		m[key] = v
	}
	return v
}
func read(s Settings) (map[string]any, string, error) {
	data, err := os.ReadFile(s.Config)
	if err != nil {
		return nil, "", errors.New("请选择可读取的 .tbls.yml")
	}
	var cfg map[string]any
	if yaml.Unmarshal(data, &cfg) != nil || cfg == nil {
		return nil, "", errors.New("请检查 YAML 格式")
	}
	data, err = os.ReadFile(s.Env)
	if err != nil {
		return cfg, "", errors.New("请将 .env 放入程序目录，或选择已有文件")
	}
	if dsn := parseDSN(data); dsn != "" {
		return cfg, dsn, nil
	}
	return cfg, "", errors.New("请在 .env 中填写 TBLS_DSN")
}

func parseDSN(data []byte) string {
	// Only consume TBLS_DSN. Preserve dollar signs in URL credentials.
	for _, line := range strings.Split(strings.TrimPrefix(string(data), "\ufeff"), "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "export ")), "=")
		if !ok || strings.TrimSpace(k) != "TBLS_DSN" {
			continue
		}
		v = strings.TrimSpace(v)
		if len(v) >= 2 && (v[0] == '"' || v[0] == 39) && v[len(v)-1] == v[0] {
			v = v[1 : len(v)-1]
		}
		if v != "" && !strings.Contains(v, "USER:PASSWORD@HOST") {
			return v
		}
	}
	return ""
}

func (a *App) Inspect(s Settings) Info {
	cfg, dsn, err := read(s)
	info := Info{Settings: s}
	if err != nil {
		info.Issue = err.Error()
	}
	if cfg != nil {
		out, _ := cfg["docPath"].(string)
		if out == "" {
			out = "dbdoc"
		}
		if !filepath.IsAbs(out) {
			out = filepath.Join(filepath.Dir(s.Config), out)
		}
		info.Output = filepath.Clean(out)
		er := section(cfg, "er")
		info.ER = er["skip"] != true
		info.Compact = section(er, "compact")["enabled"] == true
		info.Modules = section(cfg, "moduleViewpoints")["enabled"] == true
	}
	if u, e := url.Parse(dsn); e == nil && u.Scheme != "" {
		if u.Scheme == "json" {
			info.Target = "本地 JSON"
		} else {
			info.Target = u.Host + "  /  " + strings.TrimPrefix(u.Path, "/")
		}
	}
	return info
}

func generate(ctx context.Context, exe string, s Settings, check bool, log func(string)) error {
	cfg, dsn, err := read(s)
	if err != nil {
		return err
	}
	if !check && !s.Docs && !s.Excel {
		return errors.New("请至少选择一种输出格式")
	}
	root := filepath.Dir(exe)
	temp, err := os.MkdirTemp("", "fms-doc-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	out := filepath.Clean(s.Output)
	if check {
		out = filepath.Join(temp, "check")
	} else if !filepath.IsAbs(out) || filepath.Dir(out) == out {
		return errors.New("请选择专用的文档输出目录")
	}
	// Never use an existing schema for a connection check or Excel-only export.
	doc := out
	if !s.Docs {
		doc = filepath.Join(temp, "excel")
	}
	if !check && s.Docs && s.Fresh {
		if _, err = os.Stat(out); err == nil {
			for _, file := range []string{"README.md", "schema.json"} {
				if _, err = os.Stat(filepath.Join(out, file)); err != nil {
					return errors.New("仅可归档包含 README.md 和 schema.json 的文档目录")
				}
			}
			for _, p := range []string{root, s.Env, s.Config} {
				if rel, e := filepath.Rel(out, p); e == nil && filepath.IsLocal(rel) {
					return errors.New("输出目录不能包含程序或配置文件")
				}
			}
			doc, err = os.MkdirTemp(filepath.Dir(out), ".dbdoc-")
			if err != nil {
				return err
			}
			defer os.RemoveAll(doc)
		}
	}
	cfg["dsn"] = "${TBLS_DSN}"
	cfg["docPath"] = doc
	if s.Docs {
		cfg["disableOutputSchema"] = false
	}
	er := section(cfg, "er")
	er["skip"] = !s.ER
	section(er, "compact")["enabled"] = s.Compact
	section(cfg, "moduleViewpoints")["enabled"] = s.Modules
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return errors.New("无法生成临时配置")
	}
	config := filepath.Join(temp, "config.yml")
	if err = os.WriteFile(config, data, 0600); err != nil {
		return err
	}

	run := func(args ...string) error {
		c := exec.CommandContext(ctx, exe, append(args, "--config", config)...)
		c.Dir = filepath.Dir(s.Config)
		c.Env = append(os.Environ(), "TBLS_DSN="+dsn, "TBLS_DOC_PATH="+doc)
		c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		pipe, e := c.StdoutPipe()
		if e != nil {
			return e
		}
		c.Stderr = c.Stdout
		if e = c.Start(); e != nil {
			return e
		}
		scan := bufio.NewScanner(pipe)
		scan.Buffer(make([]byte, 4096), 1024*1024)
		for scan.Scan() {
			line := scan.Text()
			// Only show generated paths and known relation warnings. Arbitrary CLI
			// errors can include the connection string.
			if strings.HasPrefix(line, doc+string(os.PathSeparator)) {
				log(strings.TrimPrefix(line, doc+string(os.PathSeparator)))
			} else if strings.HasPrefix(line, "警告：虚拟关系") {
				log(line)
			} else {
				lower := strings.ToLower(line)
				for _, reason := range []string{"access denied", "authentication failed", "connection refused", "no such host", "timeout", "unknown database", "permission denied", "cannot access the file", "error 1045", "error 1049", "yaml:"} {
					if strings.Contains(lower, reason) {
						log("诊断信息 · " + reason)
						break
					}
				}
			}
		}
		if scan.Err() != nil {
			_ = c.Process.Kill()
		}
		e = c.Wait()
		if ctx.Err() != nil {
			return errors.New("任务已取消")
		}
		if e != nil {
			return errors.New("执行失败，请检查连接、配置和文件访问权限")
		}
		return nil
	}
	if check {
		log("正在读取数据源结构…")
		return run("out", "-t", "json", "-o", filepath.Join(temp, "check.json"))
	}
	if err = os.MkdirAll(doc, 0755); err != nil {
		return err
	}
	if s.Docs {
		log("正在生成数据库文档…")
		if err = run("doc", "--force"); err != nil {
			return err
		}
	}
	if s.Excel {
		log("正在导出 Excel 数据字典…")
		// Write to a temporary file first so cancellation preserves previous exports.
		dest := out
		if s.Docs {
			dest = doc
		}
		if err = os.MkdirAll(dest, 0755); err != nil {
			return err
		}
		f, e := os.CreateTemp(dest, ".schema-*.xlsx")
		if e != nil {
			return e
		}
		f.Close()
		defer os.Remove(f.Name())
		if err = run("out", "-t", "xlsx", "-o", f.Name()); err != nil {
			return err
		}
		if err = os.Rename(f.Name(), filepath.Join(dest, "schema.xlsx")); err != nil {
			return errors.New("无法保存 schema.xlsx，请关闭已打开的工作簿")
		}
		log("schema.xlsx")
	}
	if s.Docs && doc != out {
		backup := out + time.Now().Format(".backup-20060102-150405.000")
		if err = os.Rename(out, backup); err != nil {
			return err
		}
		if err = os.Rename(doc, out); err != nil {
			if restore := os.Rename(backup, out); restore != nil {
				return fmt.Errorf("原文档保存在 %s", backup)
			}
			return err
		}
		log("已归档至 " + backup)
	}
	return nil
}
