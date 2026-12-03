# new-api「OAuth 授权后补填邀请码」改动说明

在「必须邀请码注册」基础上新增：注册页恢复第三方登录入口，**授权成功后不直接建号**，而是要求填写邀请码；不填则不产生任何账号。

合并补丁：`newapi-features.patch`（包含邀请码注册、用户 RPM、本次 OAuth 补填邀请码）。

---

## 1. 交互流程

1. 注册页点 GitHub / Discord / OIDC / LinuxDO / 自定义 OAuth（`Mock OAuth` 等）。
2. 第三方授权页完成授权，回调 `/oauth/<provider>`。
3. 后端确认这是**首次登录且站点要求邀请码** → 不建号，返回：
   ```json
   {
     "success": false,
     "code": "INVITATION_CODE_REQUIRED",
     "message": "Mock OAuth authorization succeeded. Enter an invitation code to finish registration",
     "message_key": "{{provider}} authorization succeeded. Enter an invitation code to finish registration",
     "message_params": { "provider": "Mock OAuth" },
     "data": {
       "register_token": "uZaShYgFP1-RNWmeZqPtdy6vcfGHWdQPsq_bFr1KpBw",
       "expires_at": 1795710679,
       "provider": "mock",
       "provider_name": "Mock OAuth",
       "suggested_username": "mocknew",
       "email": "mock.new@example.com"
     }
   }
   ```
4. 回调页切换到「填写邀请码完成注册」界面（显示提供方、将使用的用户名）。
5. 提交邀请码 → `POST /api/oauth/register { register_token, invitation_code }` → 校验令牌、占用邀请码、建号 + 绑定第三方身份，成功后**直接签发登录会话**（等同正常登录）。
6. 用户点「取消并返回登录」或直接关页面 → 什么都不发生，**不会创建账号**（后端从头到尾没有执行建号）。

---

## 2. 后端改动

### 2.1 注册令牌（复用 `auth_flows`）

```go
AuthFlowPurposeOAuthRegister = "oauth_register"   // model/auth_flow.go
oauthRegistrationFlowTTL     = 15 * time.Minute   // controller/oauth.go
```
令牌即 `auth_flows` 的一次性 token（只存 HMAC），payload 为第三方档案：

```go
type oauthRegisterProfile struct {
    Provider       string         `json:"provider"`
    ProviderUserID string         `json:"provider_user_id"`
    Username       string         `json:"username,omitempty"`
    DisplayName    string         `json:"display_name,omitempty"`
    Email          string         `json:"email,omitempty"`
    Extra          map[string]any `json:"extra,omitempty"`
    AffiliateCode  string         `json:"affiliate_code,omitempty"`
}
```

### 2.2 不再直接建号

`findOrCreateOAuthUser` 在建号分支改成返回带档案的错误：

```go
if common.InvitationCodeRegisterEnabled {
    return nil, nil, &OAuthInvitationCodeRequiredError{
        ProviderName: provider.GetName(),
        Profile:      oauthUser,
    }
}
```
`handleOAuthLogin` 捕获后调用 `respondOAuthRegistrationPending`：签发注册令牌 + 返回上面的 JSON（**不写 users 表**）。

### 2.3 完成注册 `POST /api/oauth/register`

`controller.CompleteOAuthRegistration`（匿名接口，`CriticalRateLimit` + `anonymousRequestBodyLimit`）：

1. `GetAuthFlow(register_token, purpose=oauth_register)` 校验一次性令牌（过期/已用分别给不同提示）。
2. 提供方仍启用、`RegisterEnabled` 仍开启。
3. 再次确认第三方身份未被占用（令牌签发期间可能已在别处注册）。
4. 邮箱可用性、用户名推导（`oauthNewUserIdentity`，与普通 OAuth 建号同一套规则）。
5. `ClaimInvitationCode` 原子占用邀请码；**邀请码错误时直接返回，令牌保持有效**，用户可重试。
6. `insertNewOAuthUser`（新提取的共用函数：`InsertWithTx` + 自定义提供方写 `user_oauth_bindings`、内置提供方写 `github_id/discord_id/oidc_id/linux_do_id/wechat_id/telegram_id`，同一事务）建号。
7. 建号失败 → `ReleaseInvitationCode` 归还邀请码。
8. `BindInvitationCodeToUser` 记录使用人；`ConsumeAuthFlow` 作废令牌。
9. `setupLogin` 直接签发会话，前端拿到与普通登录一致的 `{access_token, session, user}`。

### 2.4 路由

```go
apiRouter.POST("/oauth/register", middleware.CriticalRateLimit(), middleware.DisableCache(), anonymousRequestBodyLimit, controller.CompleteOAuthRegistration)
```

---

## 3. 前端改动

- 注册页恢复第三方登录按钮（邀请码模式下不再隐藏）。
- `routes/oauth/$provider.tsx`：识别 `code === 'INVITATION_CODE_REQUIRED'` → 用 `register_token` 渲染邀请码表单，而不是跳回登录页。
- 新增 `features/auth/components/oauth-register-invitation-screen.tsx`：提供方提示、邀请码输入（RHF + Zod，必填）、将使用的用户名提示、「创建账号」「取消并返回登录」。
- `features/auth/api.ts` 新增 `completeOAuthRegistration()`（`skipBusinessError`，邀请码错误由页面自己提示，可重试）。
- 语言包：7 个 locale 共新增 8 条文案；后端消息 key 也在其中（`{{provider}} authorization succeeded...`、令牌过期/已用、身份已注册）。

---

## 4. 实测（本地 3001，mock OAuth 提供方）

```
1. 全新第三方身份授权 → 
   { "code": "INVITATION_CODE_REQUIRED",
     "data": { "register_token": "uZaShYgFP1-…", "provider_name": "Mock OAuth", "suggested_username": "mocknew" } }
   此时 users 表没有该身份的账号（建号发生在第 4 步，新账号 id=6）

2. 用错误邀请码补填 →
   { "success": false, "message": "Invalid invitation code" }    令牌仍可用

3. 用有效邀请码（故意传小写 yfgupjqg9ulnuciib）补填 →
   success=True  user=mocknew  token=eyJhbGciOiJIUzI1Ni…          （直接登录）

4. 同一个注册令牌再用一次 →
   { "success": false, "message": "The registration session has already been used, please sign in again" }

5. 该第三方身份再次 OAuth 登录（邀请码模式仍开着）→
   success=True  user=mocknew                                     （老用户直接登录）

6. 邀请码状态：YFGUPJQG9ULNUCIB → status=2（已用），used_by_user_id=6
```

---

## 5. 验证命令

```
gofmt -l controller/oauth.go model/auth_flow.go            → 无输出
go build ./controller/ ./model/ ./router/ ./middleware/     → exit 0
go build -o new-api.exe .                                   → exit 0
node node_modules/@rsbuild/core/bin/rsbuild.js build        → exit 0
# 产物校验：dist 里能找到 "Finish registration with an invitation code" 与 "INVITATION_CODE_REQUIRED"
```

---

## 6. 边界

- 注册令牌 15 分钟有效、一次性；过期或已用后需重新走第三方授权。
- 令牌只是「授权已完成的凭证」，**不含**任何会话；不提交邀请码就不会建号、不会发会话。
- 微信验证码登录（`/api/oauth/wechat`）走的是另一条路径，目前仍是「邀请码模式下不允许自动建号」；若要同样支持补填，需要给它加同样的待办档案（可作为下一步）。
- 已存在的第三方账号不受影响：授权后直接登录，不再要求邀请码。
