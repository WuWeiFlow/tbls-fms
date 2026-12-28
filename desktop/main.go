package main

import (
	"context"
	"embed"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"

	_ "github.com/databricks/databricks-sql-go"
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
	_ "github.com/mattn/go-sqlite3"
	_ "github.com/microsoft/go-mssqldb"
	_ "github.com/snowflakedb/gosnowflake/v2"

	"github.com/k1LoW/tbls/cmd"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:dist
var assets embed.FS

type App struct {
	ctx    context.Context
	root   string
	mu     sync.Mutex
	cancel context.CancelFunc
}

func main() {
	if len(os.Args) > 1 {
		prepareCLI()
		cmd.Execute()
		return
	}
	// The console subsystem keeps shells waiting and preserves CLI pipes and exit codes.
	// Detach only this process for the desktop launch.
	_, _, _ = syscall.NewLazyDLL("kernel32.dll").NewProc("FreeConsole").Call()
	exe, err := os.Executable()
	if err != nil {
		panic(err)
	}
	a := &App{root: filepath.Dir(exe)}
	err = wails.Run(&options.App{
		Title: "FMS DBDoc  ·  数据库文档", Width: 1110, Height: 800, MinWidth: 900, MinHeight: 650,
		AssetServer: &assetserver.Options{Assets: assets},
		OnStartup:   func(ctx context.Context) { a.ctx = ctx },
		OnBeforeClose: func(context.Context) bool {
			a.mu.Lock()
			defer a.mu.Unlock()
			// Let the running task finish cleanup before exiting.
			if a.cancel != nil {
				runtime.EventsEmit(a.ctx, "log", "请先停止任务或等待完成，再关闭窗口。")
				return true
			}
			return false
		},
		Bind: []interface{}{a},
	})
	if err != nil {
		os.WriteFile(filepath.Join(a.root, "startup-error.log"), []byte(err.Error()), 0600)
	}
}

func prepareCLI() {
	switch os.Args[1] {
	case "-h", "--help":
		os.Args[1] = "help"
	case "--version":
		os.Args[1] = "version"
	case "doc", "out":
		if os.Getenv("TBLS_DSN") == "" {
			if data, err := os.ReadFile(".env"); err == nil {
				if dsn := parseDSN(data); dsn != "" {
					os.Setenv("TBLS_DSN", dsn)
				}
			}
		}
		// tbls skips default config discovery when TBLS_DSN is set.
		for _, arg := range os.Args[2:] {
			if arg == "--config" || strings.HasPrefix(arg, "--config=") || strings.HasPrefix(arg, "-c") {
				return
			}
		}
		if _, err := os.Stat(".tbls.yml"); err == nil && os.Getenv("TBLS_DSN") != "" {
			os.Args = append([]string{os.Args[0], os.Args[1], "--config", ".tbls.yml"}, os.Args[2:]...)
		}
	}
}

func (a *App) Defaults() Settings {
	return Settings{Env: filepath.Join(a.root, ".env"), Config: filepath.Join(a.root, ".tbls.yml")}
}
func (a *App) Choose(kind string) (string, error) {
	if kind == "output" {
		return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "选择文档输出目录"})
	}
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: "选择配置文件", ShowHiddenFiles: true})
}
func (a *App) Open(kind, path string) error {
	path = filepath.Clean(path)
	if !filepath.IsAbs(path) || strings.HasPrefix(path, "\\\\") {
		return errors.New("请选择本机路径")
	}
	st, err := os.Stat(path)
	if err != nil {
		return errors.New("文件或目录不存在")
	}
	if kind == "folder" && st.IsDir() {
		return exec.Command("explorer.exe", path).Start()
	}
	if !st.IsDir() && (strings.HasSuffix(path, ".env") || strings.HasSuffix(path, ".yml") || strings.HasSuffix(path, ".yaml") || strings.HasSuffix(path, ".md")) {
		return exec.Command("notepad.exe", path).Start()
	}
	return errors.New("请选择本机 .env、YAML 或 Markdown 文件")
}

func (a *App) Stop() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil {
		a.cancel()
	}
}
func (a *App) Run(s Settings, check bool) error {
	a.mu.Lock()
	if a.cancel != nil {
		a.mu.Unlock()
		return errors.New("已有任务在运行")
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.cancel = cancel
	a.mu.Unlock()
	defer func() { cancel(); a.mu.Lock(); a.cancel = nil; a.mu.Unlock() }()
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return generate(ctx, exe, s, check, func(line string) { runtime.EventsEmit(a.ctx, "log", line) })
}
