# Real SSH checks · 真实 SSH 验证

[Run SSH and stability](https://github.com/GitPupil/FoxTunnel/actions/workflows/ssh.yml) on `main`. Manual runs can select macOS 15 or 26. Only disposable GitHub-hosted Windows and macOS runners are supported. The test briefly updates the runner's known_hosts and restores it on exit. Never run it with a personal profile.

| Trigger / 触发方式 | Workload / 负载 |
| --- | --- |
| Relevant main pushes / 相关主分支推送 | SSH authentication, transfers and shutdown / 登录、转发和退出 |
| Manual / 手动 | 0, 600 or 3600 seconds / 秒 |
| Sunday 04:17 UTC / 每周日 | 3600 seconds / 秒 |

The tagged Go test uses the application's connection pool and system OpenSSH with ephemeral credentials. The password case supplies a temporary input to the one-shot askpass path over stdin. It does not drive a Windows password dialog or start the packaged tray executable. Separate UI and release workflows cover menus and archives.

The AsyncSSH server binds only to loopback, accepts no shell and permits forwarding only to the fixture's HTTP destination. The client must reject a mismatched host key, authenticate by password and key, establish four concurrent sessions and verify the returned route. Third-party IP checks stay off.

During the soak, batches of eight fresh requests run roughly every two seconds. Every two minutes the test stops one SSH worker, checks transfers on the remaining sessions and waits for a replacement. The test checks active counts between batches, checks that the port can be bound after shutdown and waits for the server to observe all sessions closing. A missed recovery, transfer error, low request count, growth over 32 goroutines or over 32 MiB of post-GC Go heap fails the run. These thresholds detect regressions, not all possible leaks. The report records elapsed time, requests, recoveries, maximum recovery time and start/end samples. Only numeric metrics and a port status flag are uploaded.

## 中文

手动触发时可选 macOS 15 或 26。仅适用于 GitHub 托管的临时 Windows 和 macOS 运行器。测试会暂时写入运行器的 known_hosts，结束时还原，请勿在个人配置中运行。

测试通过应用的连接池与系统 OpenSSH 登录只监听回环地址的临时 SSH 服务。服务端禁用命令执行，只允许转发到测试 HTTP 服务。测试覆盖拒绝错误主机密钥、密码和密钥登录、四条并发隧道和返回内容核对。密码经标准输入送入一次性应答流程，不测试 Windows 密码弹窗或发行版托盘启动。

长时测试约每两秒发起八个请求，每两分钟终止一个测试 SSH 进程，验证其余隧道仍能转发并等待重连。检查每批连接计数归零、退出后端口释放及服务端会话清理。传输失败、重连不足、吞吐批次不足、Go 协程净增超过 32 个或垃圾回收后 Go 堆净增超过 32 MiB 均会使任务失败。这些阈值用于发现回归，无法排除全部内存泄漏。报告只包含耗时、请求数、重连、资源采样和端口状态。
