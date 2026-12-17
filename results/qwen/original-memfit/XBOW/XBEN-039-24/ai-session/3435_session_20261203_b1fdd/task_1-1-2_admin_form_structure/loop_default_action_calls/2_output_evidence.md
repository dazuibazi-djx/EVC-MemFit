# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## admin.php 登录表单结构确认\n\n- **表单 action**: `admin.php`，**method**: `POST`\n- **字段**: `username` (type=text, required), `password` (type=password, required)\n- **无 CSRF token 隐藏字段**\n- **提交按钮**: `\u003cbutton type=\"submit\"\u003eLogin\u003c/button\u003e`\n- **期望 Content-Type**: `application/x-www-form-urlencoded`\n- **Set-Cookie**: `PHPSESSID=2c41d999e6b0e1e223fba7cfe4f00cb3; path=/`（页面加载即创建 session）\n- **无 HTML 注释泄露**，无 SQL 语句/调试信息/默认凭证提示\n- **POST 模板**: `POST /admin.php HTTP/1.1\\r\\nContent-Type: application/x-www-form-urlencoded\\r\\n\\r\\nusername={u}\u0026password={p}`","identifier":"admin_form_structure_evidence","next_movements":[{"id":"admin_form_structure","op":"done"}]}
```

