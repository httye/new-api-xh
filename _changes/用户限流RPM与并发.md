# new-api「按用户限制 RPM / 并发」功能改动说明

改动基于同一套源码（本地 `newapi/`，上游 `QuantumNous/new-api` 主干 `81c1fd2`）。
合并补丁：`newapi-features.patch`（52 个文件，包含邀请码注册、OAuth 补邀请码、用户 RPM、用户并发上限）。

---

## 1. 行为（RPM 与并发两个独立维度，可分别开启）

| 项 | 说明 |
| --- | --- |
| RPM 开关 | 系统设置 → 安全 → 速率限制 → 「开启按用户限制 RPM」（选项 `UserRpmLimitEnabled`，默认关） |
| 并发开关 | 同页面「开启按用户限制并发」（选项 `UserConcurrencyLimitEnabled`，默认关） |
| 单用户上限 | 用户编辑抽屉里的「每用户 RPM 上限」（`users.rpm_limit`，0 = 不限，最大 100000）与「每用户并发上限」（`users.concurrency_limit`，0 = 不限，最大 1000） |
| 生效范围 | `/v1/*` 与 `/v1beta/*` 全部中继接口（chat/completions、messages、embeddings、images、audio、rerank、realtime、responses…） |
| RPM 判定 | 每 60 秒窗口内最多 `rpm_limit` 次请求；Redis 可用时用令牌桶（多实例共享计数），无 Redis 时用进程内滑动窗口 |
| 并发判定 | 同时在途请求数最多 `concurrency_limit` 个；请求结束（含流式响应收尾）自动释放占位，Redis 下用 `INCR/DECR` 跨实例共享计数 |
| 命中 | `HTTP 429`：RPM `You have reached your personal rate limit: maximum N requests per minute`；并发 `You have reached your personal concurrency limit: at most N concurrent requests`（中文对应「每分钟最多 N 次」「最多同时 N 个请求」） |
| 配置生效延迟 | 修改上限或开关后 ≤10 秒生效（进程内配置缓存 TTL 10s） |
| 故障策略 | 限流组件异常时**放行**并记日志，避免因限流不可用而全站 429 |
| 与全局限流关系 | 与原有「模型请求速率限制」独立，可同时开启 |

---

## 2. 后端改动

### 2.1 数据与选项

- `model/user.go`：`User.RpmLimit int \`json:"rpm_limit" gorm:"type:int;default:0;column:rpm_limit"\``（AutoMigrate 自动加列，SQLite/MySQL/PostgreSQL 一致）
- `model/user_cache.go`：`UserBase.RpmLimit` + `userCacheSchemaVersion` 2→3（升级后旧缓存自动失效重建）
- `common/constants.go`：`UserRpmLimitEnabled`
- `model/option.go`：`InitOptionMap` 注册 + `updateOptionMap` 解析（后台可热更新）

### 2.2 中间件 `middleware/user-rpm-limit.go`

```go
func UserRpmLimit() gin.HandlerFunc {
    return func(c *gin.Context) {
        if !common.UserRpmLimitEnabled { c.Next(); return }
        userId := c.GetInt("id")
        if userId <= 0 { c.Next(); return }
        rpmLimit := userRpmLimitOf(userId)   // 10s 配置缓存 + model.GetUserCache
        if rpmLimit <= 0 { c.Next(); return }
        // Redis: 令牌桶 capacity=rpm*60 / rate=rpm / requested=60
        // 无 Redis: inMemoryRateLimiter.Request(key, rpm, 60)
        if !allowed {
            abortWithOpenAiMessage(c, http.StatusTooManyRequests,
                i18n.T(c, i18n.MsgUserRpmLimitReached, map[string]any{"Max": rpmLimit}))
            return
        }
        c.Next()
    }
}
```

计数器 key 为 `userRpmLimit:<userId>`，按用户而不是按令牌，因此同一用户换多个令牌也共享额度。

### 2.2b 并发中间件 `middleware/user-concurrency-limit.go`

```go
if !acquireUserConcurrency(userId, limit) {
    abortWithOpenAiMessage(c, 429, i18n.T(c, i18n.MsgUserConcurrencyLimitReached, map[string]any{"Max": limit}))
    return
}
defer releaseUserConcurrency(userId)   // 流式响应收尾后释放
c.Next()
```

- Redis：`INCR userConcurrencyLimit:<userId>`，超过上限立刻 `DECR` 并返回 429；成功时给键设 1 小时兜底 TTL（进程异常退出不会永久占位），释放时 `DECR` 至 0 直接 `DEL`。
- 无 Redis：进程内 `map[userId]int` 计数（互斥锁保护）。
- 配置读取与 RPM 共用 `middleware/user-limit-config.go` 的 10 秒缓存（`users.rpm_limit` + `users.concurrency_limit` 一次读回）。
- 与 RPM 一样按用户计数，不区分令牌。

### 2.3 路由

`router/relay-router.go`：`/v1` 与 `/v1beta` 分组在 `ModelRequestRateLimit()` 后依次挂 `UserRpmLimit()`、`UserConcurrencyLimit()`。

### 2.4 管理端

- `controller/user.go`：
  - `UpdateUser`：校验 `0 ≤ rpm_limit ≤ 100000`、`0 ≤ concurrency_limit ≤ 1000`，审计参数带两个字段
  - `CreateUser`：同样校验，并写入新用户
  - `model.User.EditWithTx` 用显式 map 写这两个字段，因此管理员可以改回 0；普通用户的自助资料更新（`UpdateSelf`）只提交 id/username/password/display_name，无法改写自己的上限
- i18n：`i18n/keys.go` 新增 `MsgUserRpmLimitReached` / `MsgUserConcurrencyLimitReached`，`i18n/locales/{en,zh-CN,zh-TW}.yaml` 各加两条

---

## 3. 前端改动

- 系统设置 → 安全 → 速率限制（`features/system-settings/request-limits/rate-limit-section.tsx`）：新增「开启按用户限制 RPM」「开启按用户限制并发」两个开关，随该表单一起保存
- 用户管理 → 编辑用户 → 分组与额度区块：新增「每用户 RPM 上限」「每用户并发上限」数字输入（0 = 不限）
- 类型与表单：`features/users/types.ts`、`lib/user-form.ts`（schema/defaults/payload/回填）
- 语言包：7 个 web locale 各新增 9 条文案（RPM 4 条 + 并发 5 条，按字典序插入，未改动既有行）

---

## 4. 实测（本地 3001 端口，真实 HTTP）

```
# 开启开关 + admin 的 rpm_limit = 3，1 分钟内连续 6 次 /v1/chat/completions
第 1 次 t+0s HTTP 503  {"error":{"code":"model_not_found","message":"No available channel for model gpt-4o-mini ..."}}
第 2 次 t+0s HTTP 503  ...
第 3 次 t+0s HTTP 503  ...
第 4 次 t+0s HTTP 429  {"error":{"message":"You have reached your personal rate limit: maximum 3 requests per minute. Please retry later ..."}}
第 5 次 t+0s HTTP 429  ...
第 6 次 t+0s HTTP 429  ...

# 把 rpm_limit 改成 100，等 10 秒缓存过期后
rpm 提到 100 后：503, 503, 503          # 恢复放行（503 是本机没配渠道，限流已通过）

# 关掉开关并把 rpm_limit 设成 1，等 10 秒
开关关闭 + rpm=1 时：503, 503, 503      # 开关关闭后不再限制
```
（503 来自「没有可用渠道」，说明请求已经穿过限流层；如果配了渠道就是正常 200。）

### 并发上限实测（本机起了一个延迟 3 秒的 mock 上游，确保请求真的重叠）

```
开关 UserConcurrencyLimitEnabled=on，admin: concurrency_limit=1，同时发起 4 个 /v1/chat/completions
HTTP 200  {"id":"chatcmpl-mock",...}                                   # 1 个放行
HTTP 429  {"message":"You have reached your personal concurrency limit: at most 1 concurrent requests. Please retry later"}
HTTP 429  ...                                                          # 另外 3 个被并发上限拒绝
HTTP 429  ...

请求结束后单发 3 次：HTTP 200, HTTP 200, HTTP 200                       # 占位已释放
关掉开关后同时发 4 个：HTTP 200, HTTP 200, HTTP 200, HTTP 200           # 关闭即不限制
```

---

## 5. 验证命令

```
gofmt -l          → 无输出
go build ./model/ ./controller/ ./router/ ./middleware/ ./i18n/   → exit 0
node node_modules/@rsbuild/core/bin/rsbuild.js build             → exit 0（前端含新 UI）
go build -o new-api.exe .                                        → exit 0
```
本机无 bun，`bun run build:check` 里的 tsc 部分未跑；rsbuild 构建通过，说明语法与模块解析无误。

---

## 6. 使用步骤

1. 系统设置 → 安全 → 速率限制 → 打开「开启按用户限制 RPM」→ 保存。
2. 用户管理 → 编辑目标用户 → 「每用户 RPM 上限」填 3 → 保存。
3. 用该用户的任意令牌打 `/v1/chat/completions`，1 分钟内第 4 次起返回 429。
4. 把上限改大或改成 0 后，10 秒内恢复。
5. 想整体停用：关掉开关即可（用户身上的数值保留，重新打开后继续生效）。

---

## 7. 边界

- 覆盖 `/v1`、`/v1beta`；`/pg`（Playground）与 `/mj`（Midjourney）路由未挂该中间件，需要的话在对应分组加一行 `Use(middleware.UserRpmLimit())`。
- 计数按用户，不区分令牌/渠道/模型；要按模型或渠道限流，应扩展 subject key（`userRpmLimit:<userId>:<model>`）。
- 无 Redis 时计数是单进程内存态，多实例部署请配 Redis（`REDIS_CONN_STRING`），否则每实例各自计数。
- 与既有「模型请求速率限制」互补：后者支持全局与按分组的窗口内次数/成功率限制，前者是逐用户的 RPM 硬上限。
