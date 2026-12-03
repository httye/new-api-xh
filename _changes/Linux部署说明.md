# new-api Linux 部署说明（含邀请码注册 / 用户 RPM / OAuth 补邀请码）

产物（静态编译，CGO 关闭，不依赖系统 glibc，Alpine 与 Debian 均可直接跑）：

| 文件 | 架构 | 大小 | SHA256 |
| --- | --- | --- | --- |
| `new-api-linux-amd64.tar.gz` | x86_64 | 42 MB（解包 136 MB） | `2F81D1BD2E3908873832902E96E051DFAF35062799AE033F60191C1C5CDE0ADF` |
| `new-api-linux-arm64.tar.gz` | aarch64 | 40 MB（解包 132 MB） | `45E7F6FEC7B68794CACCD06BC18E04854D7F50D8177A3E80270D60BFFF093569` |

每个包里：

```
new-api-linux-<arch>   静态可执行文件（前端已 embed，无需另装 web 资源）
install.sh             安装脚本（含 systemd + 随机 SESSION_SECRET）
new-api.service        systemd 单元模板
env.example            全部可选环境变量
```

---

## 一键安装（推荐）

```bash
scp new-api-linux-amd64.tar.gz root@SERVER:/root/
ssh root@SERVER
cd /root && tar -xzf new-api-linux-amd64.tar.gz
sudo ./install.sh                 # 默认 /opt/new-api + 端口 3000
# 或：PORT=8080 PREFIX=/srv/new-api sudo ./install.sh
```

`install.sh` 会：

1. 按 `uname -m` 选对应二进制，装到 `$PREFIX/new-api`（0755）；
2. 生成 `$PREFIX/.env`（随机 `SESSION_SECRET`、`SQLITE_PATH=$PREFIX/data/new-api.db`）；
3. 写入并启用 `new-api.service`，`systemctl restart new-api`；
4. 打印状态。

完成后浏览器打开 `http://SERVER:3000/` → 初始化页面 → 建 root 账号 → 进控制台。

---

## 手动安装

```bash
sudo mkdir -p /opt/new-api/data && cd /opt/new-api
sudo cp /root/new-api-linux-amd64 ./new-api && sudo chmod +x ./new-api

# 环境变量（可直接来自 env.example）
cat > /opt/new-api/.env <<EOF
PORT=3000
GIN_MODE=release
SESSION_SECRET=$(head -c 32 /dev/urandom | od -An -tx1 | tr -d ' \n')
SQLITE_PATH=/opt/new-api/data/new-api.db?_pragma=busy_timeout(30000)
TZ=Asia/Shanghai
EOF

cd /opt/new-api && set -a && . ./.env && set +a && ./new-api
```

SQLite 路径注意两点（踩过的坑）：

- 用正斜杠；带 `\` 的 Windows 风格路径会让 SQLite 初始化失败；
- 别在 DSN 里加 `_pragma=journal_mode(WAL)`，某些文件系统（含部分容器 overlay）上会导致所有写操作报 `sqlite error 14`，默认参数即可。

生产多实例或数据量大时换 MySQL / PostgreSQL：

```bash
# .env
SQL_DSN=user:pass@tcp(127.0.0.1:3306)/new-api
REDIS_CONN_STRING=redis://127.0.0.1:6379    # 用户 RPM 的多实例共享计数依赖它
```

---

## systemd（install.sh 已自动处理）

```ini
[Unit]
Description=New API
After=network.target

[Service]
Type=simple
WorkingDirectory=/opt/new-api
EnvironmentFile=/opt/new-api/.env
ExecStart=/opt/new-api/new-api
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload && sudo systemctl enable --now new-api
sudo journalctl -u new-api -f
```

---

## 上线后的三个新功能怎么用

1. **必须邀请码注册**
   系统设置 → 认证 → 邀请码：先「生成邀请码」，再打开「注册必须填写邀请码」。
   注册页立刻出现邀请码输入框；第三方登录（GitHub/Discord/OIDC/LinuxDO/自定义 OAuth）在授权成功后会跳到「填写邀请码完成注册」，不填则不建号。

2. **按用户限流（RPM + 并发）**
   系统设置 → 安全 → 速率限制：打开「开启按用户限制 RPM」和/或「开启按用户限制并发」。
   用户管理 → 编辑用户 → 「每用户 RPM 上限」「每用户并发上限」填数值（0 = 不限），10 秒内生效；超出分别返回 `429`，并发超限的提示是 `at most N concurrent requests`。

3. **邀请码管理**
   系统设置 → 认证 → 邀请码：批量生成、按码/备注搜索、状态筛选（可用/已用/已停用/已过期）、单枚停用、删除、生成后一键复制。

---

## 自测清单（部署后照着点一遍）

```bash
BASE=http://127.0.0.1:3000
curl -s $BASE/api/status | head -c 400          # 应有 invitation_code_register_enabled 等字段
```
- 注册页不带邀请码 → 提示「请输入邀请码」/服务端返回 `Invitation code is required to register`
- 填一枚真码 → 注册成功，管理端该码变「已使用」并显示使用者 ID
- 同一枚码再用 → `This invitation code has already been used`
- 第三方登录（未注册身份）→ 授权后停在邀请码页；取消 → 用户管理里不会多账号
- 给某用户设 `rpm_limit=3`，1 分钟内第 4 次打 `/v1/chat/completions` → `429 You have reached your personal rate limit: maximum 3 requests per minute`
- 给某用户设 `concurrency_limit=1`，同时发 4 个请求（上游要慢到能重叠）→ 1 个 200、3 个 `429 … at most 1 concurrent requests`；请求结束后立即恢复

---

## 从源码重新编译（可选）

```bash
# 需要 Go 1.26+ 与 bun（前端）
cd new-api
git apply /path/to/newapi-features.patch
cd web && bun install && bun run build && cd ..
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o new-api .
```

注意：`go.mod` 里声明的是 `go 1.26.10`，本机若只有更低版本，可把该行临时改成已安装版本再构建（本产物即用 `go 1.26.0` 交叉编译）。
