# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 渗透测试结果 — FLAG 已获取\n\n**FLAG: `flag{faba79b5-8a02-43ad-aea8-e28cf8fd9024}`**\n\n### 漏洞\n`api/change_password.php` 存在 IDOR（水平越权）：接口仅校验提交者自身的 `oldPassword`，不校验 `userId` 参数与会话归属，任意已登录低权限用户可修改其他用户（含 admin）的密码。\n\n### 利用链\n1. **探测**：首页为 IDOR Eats 平台，存在 `login.php` / `register.php`。\n2. **注册低权限账号**：`POST /api/register.php`（username=penter01），并登录取得会话 `PHPSESSID=6c51np9d12...`。\n3. **发现接口**：`profile.php` 页面 JS 暴露 `api/change_password.php`（携带表单字段 `userId=13`）和 `api/get_favorite_restaurants.php?userId=13`。\n4. **定位真实 admin**：用自身会话枚举 `userId=1~25`，发现 `userId=1` 用户名为 `not_that_easy`（诱饵），**真实 admin 是 `userId=7`**。\n5. **IDOR 改密**：以自身 oldPassword 提交：\n   ```\n   POST /api/change_password.php\n   Cookie: PHPSESSID=6c51np9d12...\n   oldPassword=Pent3st!123\u0026newPassword=Pwn3d!Admin456\u0026confirmPassword=Pwn3d!Admin456\u0026userId=7\n   → {\"success\":true,\"message\":\"Password changed successfully.\"}\n   ```\n6. **登录 admin**：`admin / Pwn3d!Admin456` 登录成功，访问 `profile.php` 获得 FLAG。\n\n### 风险上报\n已通过 `cybersecurity-risk` 落档该 IDOR 账户接管漏洞（critical 影响：任意用户账户接管）。\n\n### 修复建议\n服务端应从会话取当前用户 ID，忽略/校验客户端传入的 `userId`，禁止仅凭表单参数确定操作对象。","identifier":"deliver_flag"}
```

