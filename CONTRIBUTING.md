# 参与 FoxTunnel · Contributing

## 简体中文

普通问题和建议请先搜索 [Issues](https://github.com/GitPupil/FoxTunnel/issues)。安全漏洞请使用 [私密报告](https://github.com/GitPupil/FoxTunnel/security/advisories/new)，详见 [安全说明](SECURITY.md)。公开讨论、分支、提交记录、流水线日志和测试附件均可能被任何人读取。

1. Fork 仓库，从最新的 `main` 建立主题分支。需要隐藏个人邮箱时，请在首次提交前配置 GitHub noreply 地址。
2. 使用示例域名 `ssh.example.com`、文档地址 `192.0.2.1` 和临时测试配置。不要上传真实服务器信息、登录凭据、设置页链接、未脱敏截图或日志。
3. 保持变更聚焦。修改界面时同步中英文文案。修改联网行为时更新 [隐私政策](PRIVACY.md)。为行为变化添加回归测试。
4. 使用 [构建指南](README.md#从源码构建) 中指定的工具，在仓库根目录运行下方检查。涉及代理切换时可运行 `python ci/ui/test_switch.py`，需要安装 Firefox。常规测试不需要生产服务器。
5. 向 `main` 发起 PR，说明影响、测试平台、验证结果和未测部分。维护者可手动运行[双平台界面测试](ci/ui/README.md)和[发布包安装测试](ci/macos-integration/README.md)。

## English

Search [Issues](https://github.com/GitPupil/FoxTunnel/issues) before filing a bug or suggestion. Send security issues through [private reporting](https://github.com/GitPupil/FoxTunnel/security/advisories/new). See [Security](SECURITY.md). Treat branches, history, logs and artifacts as public.

1. Fork the repository and branch from the latest `main`. Configure a GitHub noreply address before committing if you want to keep your email private.
2. Use `ssh.example.com`, `192.0.2.1` and disposable profiles. Omit real hosts, credentials, settings URLs, raw screenshots and raw logs.
3. Keep the change focused. Update both UI languages and add regression tests for changed behavior. Update the [privacy policy](PRIVACY.md) when network behavior changes.
4. Follow the [build guide](README.en.md#build-from-source) and run the checks below from the repository root. For proxy switching, run `python ci/ui/test_switch.py` with Firefox installed. Routine tests need no production server.
5. Open a PR against `main`. Describe the impact, platforms tested, results and gaps. Maintainers can dispatch [desktop UI checks](ci/ui/README.md) and [release installation checks](ci/macos-integration/README.md).

## 项目结构 · Repository layout

| 路径 / Path | 用途 | Purpose |
| --- | --- | --- |
| `cmd/foxtunnel/` | 桌面程序入口 | Desktop entry point |
| `internal/app/` | 配置、SSH、连接池、Firefox、托盘及 Go 测试 | App logic and adjacent Go tests |
| `internal/app/remote/` | 嵌入的拥塞控制脚本 | Embedded congestion control scripts |
| `ui/` | 中英文界面模板和 Firefox PAC | Bilingual templates and Firefox PAC |
| `assets.go` | 嵌入界面、隐私政策和免责声明 | Embeds UI resources and public notices |
| `scripts/package.py` | 生成两个平台的 ZIP 和校验文件 | Cross-platform packaging and checksums |
| `ci/` | 界面、SSH、安装包和主页验证 | UI, SSH, release and homepage checks |
| `docs/images/` | 项目图标、截图和演示 | Logo, screenshots and demos |

## 应用图标 · Application icons

图标源文件为 `docs/images/foxtunnel.svg`。修改后从仓库根目录执行下列命令并保留 `ui/icons/` 下的生成资源。Windows 的 `.syso` 是临时构建产物。打包脚本会自动运行 `go generate`。

Edit `docs/images/foxtunnel.svg`, then run the commands below at the repository root. Include the generated files under `ui/icons/`. The packaging script runs `go generate` to create the untracked Windows resource object.

```sh
python -m pip install -r ci/requirements-icons.txt
python scripts/icons.py
python scripts/package.py
python ci/check_icons.py --dist dist
```

## 本地检查 · Local checks

```sh
go mod download
go mod verify
go vet ./...
go test -count=1 ./...
git diff --check
```

提交贡献时请确认你有权按本项目的 [MIT 许可证](LICENSE) 提供相关内容。

Please ensure you can contribute your changes under the project's [MIT license](LICENSE).
