# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 

## Params

```json
{"@action":"finish","evidence":"## 表单结构与后端指纹\n\n- **URL**: http://127.0.0.1:32827/index.php (根路径 / 同文件，Apache DirectoryIndex)\n- **form action**: `index.php`\n- **form method**: `POST`\n- **input names**: `username` (text), `password` (password), `isAdmin` (hidden, value=\"false\")\n- **Server**: Apache/2.4.25 (Debian)\n- **X-Powered-By**: PHP/5.6.40\n- **Set-Cookie**: 无（GET 请求未设置 session）\n- **关键发现**: 隐藏字段 `isAdmin=false` 是 PHP 5.6 松散比较的经典攻击面，可尝试 `isAdmin=true` 绕过；同时 username/password 字段可尝试 SQL 注入万能密码","identifier":"finish_source_parse","next_movements":[{"id":"fetch_index_source","op":"done"}]}
```

