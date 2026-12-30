package main

import (
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/xo/dburl"
)

func checkConnection(ctx context.Context, s Settings) error {
	dsn, err := connectionDSN(s)
	if err != nil {
		return err
	}
	if path, ok := strings.CutPrefix(dsn, "json://"); ok {
		if !filepath.IsAbs(path) {
			path = filepath.Join(filepath.Dir(s.Config), path)
		}
		f, err := os.Open(path)
		if err != nil {
			return errors.New("无法打开本地 JSON 文件")
		}
		defer f.Close()
		if st, err := f.Stat(); err != nil || !st.Mode().IsRegular() {
			return errors.New("请选择本地 JSON 文件")
		}
		return nil
	}
	u, err := url.Parse(dsn)
	if err != nil || u.Scheme == "" {
		return errors.New("请检查连接地址格式")
	}
	if engines[u.Scheme] == "MySQL" || engines[u.Scheme] == "MariaDB" {
		// These are documentation options, not MySQL session variables.
		q := u.Query()
		q.Del("show_auto_increment")
		q.Del("hide_auto_increment")
		u.RawQuery = q.Encode()
		dsn = u.String()
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	db, err := dburl.Open(dsn)
	if err != nil {
		return errors.New("请检查连接参数及数据库驱动是否支持连接测试")
	}
	defer db.Close()
	err = db.PingContext(ctx)
	if err == nil {
		return nil
	}
	// Driver errors can contain credentials. Return only known diagnostics.
	msg := strings.ToLower(err.Error())
	switch {
	case errors.Is(ctx.Err(), context.Canceled):
		return errors.New("测试已取消")
	case errors.Is(ctx.Err(), context.DeadlineExceeded), strings.Contains(msg, "timeout"):
		return errors.New("连接超时，请检查网络、主机和端口")
	case strings.Contains(msg, "unknown database"), strings.Contains(msg, "does not exist"), strings.Contains(msg, "cannot open database"):
		return errors.New("数据库不存在或无权访问，请检查库名和权限")
	case strings.Contains(msg, "access denied"), strings.Contains(msg, "authentication failed"), strings.Contains(msg, "login failed"):
		return errors.New("登录失败，请检查用户名、密码和访问权限")
	case strings.Contains(msg, "certificate"), strings.Contains(msg, "tls"):
		return errors.New("安全连接失败，请检查 TLS 和证书设置")
	default:
		return errors.New("连接失败，请检查主机、端口和数据库服务")
	}
}
