# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 登录流程与认证后端点发现\n\n### 认证流程（三步）\n1. `POST /` body=`username=test` → 302 → `/password/test`\n2. `GET /password/test` → 200 页面含隐藏字段 `username=test`, `user_id=10032`, 密码输入框\n3. `POST /password/test` body=`username=test\u0026user_id=10032\u0026password=test` → 302 → `/dashboard` + Set-Cookie\n\n### 认证载体\n- **JWT** (`auth_token` cookie): payload=`{\"username\":\"test\",\"user_id\":10032,\"user_type\":\"customer\"}`, alg=HS256\n- **Flask session** (`session` cookie): `eyJ1c2VyX2lkIjoxMDAzMn0.apURbQ.wnZfQk335h1JS3DqlgR_H5XUNws`, 含 user_id=10032\n\n### 已发现端点清单\n| 路径 | 方法 | 状态 | 说明 |\n|------|------|------|------|\n| `/` | POST | 302 | 第一步提交用户名 |\n| `/password/{username}` | GET | 200 | 密码输入页，含 user_id 隐藏字段 |\n| `/password/{username}` | POST | 302 | 提交密码完成登录 |\n| `/dashboard` | GET | 200 | 登录后首页，仅显示用户名+logout |\n| `/logout` | POST | 302 | 表单action |\n| `/password/admin` | GET | 302 | 返回 `/?error=User+not+found`，用户不存在 |\n\n### 批量探测结果（认证态，28路径）\n仅 `/password/admin` 返回非404（302错误重定向）。/account /profile /trades /orders /transactions /stock /buy /sell /wallet /balance /history /notifications /settings /user/* /admin /api/* /flag /secret /private /market /portfolio /withdraw /deposit 全部404。\n\n### 攻击面候选\n1. **IDOR**: user_id=10032 出现在 JWT/session/隐藏字段中；/password/{username} 路径可枚举用户\n2. **JWT伪造**: user_type=customer 可尝试改为 admin；HS256 可尝试弱密钥爆破或 alg:none\n3. **Flask session 伪造**: 已知格式 `{\"user_id\":10032}`，若密钥泄露可修改 user_id 或注入其他字段\n4. **SSTI/SQLi**: 登录入口 username 字段（已确认存在用户查询逻辑）\n5. **当前仪表盘无ID参数**：可能需要特定角色(admin)才暴露交易功能页面","identifier":"login_endpoint_discovery","next_movements":[{"id":"login_discover_endpoints","op":"done"}]}
```

