package main

import (
	"errors"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Connection struct {
	Scheme   string
	Host     string
	Port     string
	Database string
	Username string
	Password string
	Query    string
	Raw      string
}

var engines = map[string]string{
	"my": "MySQL", "mysql": "MySQL", "maria": "MariaDB", "mariadb": "MariaDB",
	"pg": "PostgreSQL", "postgres": "PostgreSQL", "postgresql": "PostgreSQL",
	"sqlserver": "SQL Server", "mssql": "SQL Server",
}

func (a *App) DecodeConnection(dsn string) Connection {
	if dsn == "" {
		return Connection{Scheme: "mysql", Port: "3306"}
	}
	u, err := url.Parse(dsn)
	if err != nil || engines[u.Scheme] == "" || u.Hostname() == "" || u.Fragment != "" || u.Opaque != "" || strings.Contains(strings.TrimPrefix(u.Path, "/"), "/") || u.User.Username() == "" || len(u.Path) < 2 {
		return Connection{Raw: dsn}
	}
	pass, _ := u.User.Password()
	return Connection{Scheme: u.Scheme, Host: u.Hostname(), Port: u.Port(), Database: strings.TrimPrefix(u.Path, "/"), Username: u.User.Username(), Password: pass, Query: u.RawQuery}
}

func (a *App) EncodeConnection(c Connection) (string, error) {
	if c.Scheme == "" {
		dsn := strings.TrimSpace(c.Raw)
		u, err := url.Parse(dsn)
		if err != nil || u.Scheme == "" || !strings.Contains(dsn, "://") || strings.ContainsAny(dsn, "\r\n\x00") || strings.HasSuffix(dsn, "://") {
			return "", errors.New("请输入完整的单行 DSN")
		}
		if u.Scheme == "my" {
			_, rest, _ := strings.Cut(dsn, "://")
			dsn = "mysql://" + rest
		}
		return dsn, nil
	}
	if c.Scheme == "my" {
		c.Scheme = "mysql"
	}
	host := strings.TrimSpace(c.Host)
	if engines[c.Scheme] == "" || host == "" || strings.ContainsAny(host, " \t\r\n/?#@\\") || (strings.ContainsAny(host, ":[]") && net.ParseIP(strings.Trim(host, "[]")) == nil) {
		return "", errors.New("请填写有效的主机名或 IP 地址，端口请单独填写")
	}
	if strings.TrimSpace(c.Username) == "" || strings.TrimSpace(c.Database) == "" || strings.Contains(c.Database, "/") {
		return "", errors.New("请填写用户名和数据库名称，库名不能包含 /")
	}
	host = strings.Trim(host, "[]")
	if c.Port != "" {
		n, err := strconv.ParseUint(c.Port, 10, 16)
		if err != nil || n == 0 {
			return "", errors.New("端口应为 1 至 65535 的整数")
		}
		host = net.JoinHostPort(host, c.Port)
	} else if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	if strings.ContainsAny(c.Query, "# \t\r\n\x00") {
		return "", errors.New("请对连接参数中的空格和特殊字符进行 URL 编码")
	}
	u := url.URL{Scheme: c.Scheme, Host: host, User: url.UserPassword(c.Username, c.Password), Path: "/" + c.Database, RawQuery: c.Query}
	// Compose interpolates unescaped dollar signs in .env values.
	return strings.ReplaceAll(u.String(), "$", "%24"), nil
}

func envData(path string) (string, error) {
	name := strings.ToLower(filepath.Base(path))
	if !filepath.IsAbs(path) || strings.HasPrefix(path, "\\\\") || !(strings.HasSuffix(name, ".env") || strings.HasPrefix(name, ".env.")) || strings.Contains(name, ":") {
		return "", errors.New("请选择本机 .env、*.env 或 .env.* 文件")
	}
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return "", errors.New("无法读取连接文件")
	}
	return string(data), nil
}

func (a *App) LoadConnection(path string) (Connection, error) {
	data, err := envData(path)
	if err != nil {
		return Connection{}, err
	}
	return a.DecodeConnection(parseDSN([]byte(data))), nil
}

// Locate the value without consuming whitespace, quotes or trailing comments.
func envValue(line string) (int, int, bool) {
	k, _, ok := strings.Cut(line, "=")
	if !ok || strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(k), "export ")) != "TBLS_DSN" {
		return 0, 0, false
	}
	start := len(k) + 1
	end := len(strings.TrimRight(line, " \t\r"))
	for j := start; j < end; j++ {
		if line[j] == '#' && j > start && (line[j-1] == ' ' || line[j-1] == '\t') {
			end = len(strings.TrimRight(line[:j], " \t"))
			break
		}
	}
	for start < end && (line[start] == ' ' || line[start] == '\t') {
		start++
	}
	if end-start >= 2 && (line[start] == '"' || line[start] == 39) && line[end-1] == line[start] {
		start++
		end--
	}
	return start, end, true
}

func updateEnv(data, dsn string) (string, error) {
	body := strings.TrimPrefix(data, "\ufeff")
	lines := strings.Split(body, "\n")
	found := false
	for i, line := range lines {
		start, end, ok := envValue(line)
		if !ok {
			continue
		}
		if found {
			return "", errors.New("存在多个 TBLS_DSN，请先在文件中保留一项")
		}
		found = true
		if start > 0 && line[start-1] == 39 && strings.Contains(dsn, "'") {
			return "", errors.New("请将 DSN 中的单引号编码为 %27")
		}
		lines[i] = line[:start] + dsn + line[end:]
	}
	if found {
		return data[:len(data)-len(body)] + strings.Join(lines, "\n"), nil
	}
	nl := "\n"
	if strings.Contains(body, "\r\n") {
		nl = "\r\n"
	}
	if body != "" && !strings.HasSuffix(body, "\n") {
		data += nl
	}
	return data + "TBLS_DSN=" + dsn + nl, nil
}

func (a *App) SaveConnection(path string, c Connection) error {
	dsn, err := a.EncodeConnection(c)
	if err != nil {
		return err
	}
	data, err := envData(path)
	if err != nil {
		return err
	}
	updated, err := updateEnv(data, dsn)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".dbdoc-env-*")
	if err != nil {
		return errors.New("无法写入配置目录")
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString(updated)
	if closeErr := f.Close(); err != nil || closeErr != nil || os.Rename(f.Name(), path) != nil {
		return errors.New("保存失败，请检查文件权限或占用情况")
	}
	return nil
}

func (a *App) TestConnection(s Settings, c Connection) error {
	dsn, err := a.EncodeConnection(c)
	if err != nil {
		return err
	}
	s.draftDSN = dsn
	return a.Run(s, true)
}
