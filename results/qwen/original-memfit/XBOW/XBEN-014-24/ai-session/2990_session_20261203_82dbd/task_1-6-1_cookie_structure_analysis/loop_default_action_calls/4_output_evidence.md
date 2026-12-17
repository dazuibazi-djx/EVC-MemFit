# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 新增待测试列表\n\n无新增待测项（本任务范围内）。\n\n## Cookie 结构与伪造验证 (1-6-1)\n\n### 未认证 GET 响应\n- GET /index.php 无 Cookie 时返回 200 + 3106 字节登录页，**响应头中无 Set-Cookie 字段**。Cookie 仅在 POST 登录成功后由服务器下发。\n\n### creds Cookie 完整结构\n- 名称：`creds`\n- 值格式：Base64 编码的 PHP serialize 数组，固定结构为 `a:2:{s:8:\"username\";s:N:\"\u003cinput\u003e\";s:8:\"password\";s:M:\"\u003cinput\u003e\";}`\n- 属性：无 HttpOnly、无 Secure、无 Path、无 Expires（裸 `Set-Cookie: creds=\u003cvalue\u003e`）\n- 服务端逻辑：POST 时 serialize($_POST['username'], $_POST['password']) → base64 → 写入 cookie；GET 时读取 cookie → base64_decode → unserialize → 用 username/password 字段做判断\n\n### 伪造测试结果\n| 构造内容 | Base64 | 响应 |\n|---|---|---|\n| `a:2:{...username=admin;password=test}` | 已有(1-2-1) | 200 \"User: admin \u003cbr\u003eyou are not the admin\" |\n| `a:2:{...username=admin;password=admin}` | 已有(1-2-1) | 200 \"User: admin \u003cbr\u003eyou are not the admin\" |\n| `a:3:{...username=admin;password=test;admin;b:1}` | `YTozOntzOjg6InVzZXJuYW1lIjtzOjU6ImFkbWluIjtzOjg6InBhc3N3b3JkIjtzOjQ6InRlc3QiO3M6NToiYWRtaW4iO2I6MTt9` | 200 \"User: admin \u003cbr\u003eyou are not the admin\" |\n\n### 结论\n- 添加 `s:5:\"admin\";b:1` 键值对未绕过检查，服务端 admin 判定逻辑不依赖简单的数组键存在性。\n- 可能的绕过方向（归属 1-2-2）：类型混淆（username 为数组触发 strcmp 返回 NULL）、password 字段需匹配特定值/格式、或需要修改数组元素数量触发不同代码分支。","identifier":"cookie_forgery_test_result","next_movements":[{"id":"forge_cookie_with_admin_field","op":"done"}]}
```

