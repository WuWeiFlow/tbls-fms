# FMS DBDoc Windows 桌面版

复制 FMS-DBDoc.exe、.env 和 .tbls.yml 到同一可写目录即可。适用于 Windows x64，图形界面需要 WebView2 运行时。无需另带 tbls-fms.exe 或启动脚本。双击时控制台可能短暂闪现。

1. 将服务器的 .env 和 .tbls.yml 复制到该目录。也可使用 deploy/.env.example 和 deploy/tbls.example.yml 作为模板。请勿提交包含密码的文件。
2. .env 需包含一行完整的 `TBLS_DSN=my://用户名:密码@主机:3306/库名`。特殊字符按 URL 规则编码。只读取 TBLS_DSN，不解析 Docker Compose 变量引用或行尾注释。
3. 双击 FMS-DBDoc.exe，确认输出目录，点击“测试连接”验证是否能读取数据库结构。测试使用临时目录，不会复用旧 schema.json。
4. 选择生成内容后点击“开始生成”。数据库文档包含 README.md 和 schema.json，Excel 文件名为 schema.xlsx。相对路径以规则文件所在目录为准。外部编辑配置后点击“重新加载”。本次选项不会回写配置文件。
5. 默认覆盖同名文件，旧文件可能保留。勾选“归档后重建”时，原目录需包含 README.md 和 schema.json，且不能包含程序或配置文件。新文档生成成功后，原目录改名为带时间戳的备份。请为文档指定专用目录。

## 命令行

在放有两个配置文件的目录打开 PowerShell。程序带参数启动时使用原 tbls 命令行，保留输出重定向和退出码。doc 和 out 从当前目录的 .env 读取 TBLS_DSN，已有环境变量优先。使用 --config 可指定其他规则文件。

```powershell
.\FMS-DBDoc.exe --help
.\FMS-DBDoc.exe doc --force
.\FMS-DBDoc.exe out -t xlsx -o schema.xlsx
```

out 优先读取已生成的 schema.json，需要最新结构时请先运行 doc。其他子命令沿用原 tbls 的环境变量和参数规则。

## 从源码构建

在项目根目录用 Windows PowerShell 执行以下命令。需要 Go 1.25、Node.js 22 和 npm。先关闭运行中的桌面程序。

```powershell
$env:CGO_ENABLED = "0"
Set-Location desktop
npm.cmd ci
npm.cmd run build
$env:FMS_TEST_EXE = "E:\projects\dbdoc\FMS-DBDoc.exe"
go build -tags "production timetzdata minicore_disabled" -ldflags "-s -w" -o $env:FMS_TEST_EXE .
go test -v .
```

集成测试只读取仓库里的 testdata/testdb.json。此构建面向远程数据库，未启用需要 CGO 的本地 SQLite 驱动。
