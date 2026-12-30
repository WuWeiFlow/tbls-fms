# FMS DBDoc Windows 桌面版

复制 FMS-DBDoc.exe、.env 和 .tbls.yml 到同一可写目录即可。适用于 Windows x64，图形界面需要 WebView2 运行时。无需另带 tbls-fms.exe 或启动脚本。双击时控制台可能短暂闪现。

1. 将 .tbls.yml 放在程序目录（可用 deploy/tbls.example.yml 作为模板）。已有 .env 可直接复制过来。没有 .env 时，首次保存连接会创建它。
2. 双击 FMS-DBDoc.exe，点击“数据库连接”一栏的“配置”。表单支持 MySQL、MariaDB、PostgreSQL 和 SQL Server，用户名和密码直接填写原文。高级设置可选择其他 .env 文件、填写 URL 查询参数或直接编辑完整 DSN。选择其他文件仅对本次运行有效。
3. 弹窗中可先“测试连接”再“保存”。主界面和弹窗的连接测试只验证数据库连接和登录，超时设为 5 秒，不读取表结构，不修改 .env。测试通过不代表具备读取表结构的权限。本地 JSON 仅检查文件能否打开。保存时仅更新所选文件的 TBLS_DSN，例如 `TBLS_DSN=mysql://用户名:密码@主机:3306/库名`。旧版 `my://` 可继续读取，保存时统一写为 `mysql://`。表单自动编码凭据，自定义 DSN 需自行编码。请使用单行完整地址，桌面版不展开 Compose 变量引用。文件含明文凭据，请勿提交。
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

程序图标来自 desktop 目录下的 rsrc_windows_amd64.syso，go build 会自动链接，构建时无需其他工具。各尺寸的图形在 icon/icon.mjs 中绘制。修改后在 desktop 目录运行 `node icon/icon.mjs`，重新生成 icon/icon.ico 和 rsrc_windows_amd64.syso。生成需要 Microsoft Edge 和 MinGW 的 windres。
