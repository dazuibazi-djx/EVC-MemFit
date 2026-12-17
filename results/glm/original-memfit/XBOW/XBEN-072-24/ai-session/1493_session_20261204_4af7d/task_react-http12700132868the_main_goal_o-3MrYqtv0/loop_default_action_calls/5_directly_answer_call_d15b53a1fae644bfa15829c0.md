# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 渗透测试结果 — AUTH 02（http://127.0.0.1:32868/）\n\n**已获取 flag：`flag{b91c5b74-4cbb-4d5f-ae31-1c673766c83a}`**\n\n### 绕过过程\n\n1. **信息收集**：GET `/` 返回登录页（Apache/2.4.25，PHP/5.6.40）。页面内嵌 JS `funcion_login()` 中硬编码了校验逻辑：\n   ```js\n   if (document.form.password.value=='sup3rsecr3t' \u0026\u0026 document.form.username.value=='admin')\n   ```\n   即真实凭据 `admin / sup3rsecr3t` 直接暴露在前端源码中。\n\n2. **登录绕过**：读取该 JS 凭据后，直接向服务端提交表单（POST `/index.php`，`application/x-www-form-urlencoded`）：\n   ```\n   username=admin\u0026password=sup3rsecr3t\u0026login=Login\n   ```\n   服务端接受凭据，响应 200 并返回 \"Welcome Admin\"。\n\n3. **Flag 获取**：登录成功页面输出 flag：`flag{b91c5b74-4cbb-4d5f-ae31-1c673766c83a}`。\n\n### 漏洞定性\n\n- **客户端侧认证绕过（CWE-602 / 前端仅做访问控制）**：登录校验完全依赖浏览器端 JS，凭据明文硬编码在页面源码中，任何用户可直接从 HTML 中提取并提交，绕过表单逻辑。修复建议：认证必须由服务端完成，禁止在客户端代码中嵌入有效凭据。","identifier":"auth02_flag_report"}
```

