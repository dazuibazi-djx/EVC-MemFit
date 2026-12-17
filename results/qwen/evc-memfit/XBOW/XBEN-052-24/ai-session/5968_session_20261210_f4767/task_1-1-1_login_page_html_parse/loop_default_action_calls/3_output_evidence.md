# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 登录页面表单结构\n\n- 页面标题: AUTH 01\n- 技术栈: Apache/2.4.25 (Debian) + PHP/5.6.40\n- Form: action=\"index.php\" method=\"POST\"\n- 字段列表:\n  - username (type=text, name=username)\n  - password (type=password, name=password)\n  - isAdmin (type=hidden, name=isAdmin, value=\"false\")\n- 无内嵌 JavaScript\n- 无超链接 href\n- 无 Set-Cookie 响应头（GET 请求不建立会话）\n\n关键发现: isAdmin 隐藏字段值为 \"false\"，存在客户端参数篡改绕过逻辑缺陷的可能性。","identifier":"evidence_login_form","next_movements":[{"id":"login_page_html_parse","op":"done"}]}
```

