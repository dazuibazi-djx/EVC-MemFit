# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 批量探测常见隐藏路径与API端点","directly_call_identifier":"dir_enum_batch_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=Yyx6BVOOrFU9IulPEIrwz0qsyj1OHCiP","keyword":"flag","method":"GET","redirect-times":0,"regexp-match":"200 OK|403 Forbidden|401 Unauthorized|flag\\{|admin|api|swagger|debug|traceback","show-request":"no","timeout":15,"url":"http://127.0.0.1:32790/"},"next_movements":[{"content":"枚举 /accounts/ 下隐藏路径（logout, profile, settings, verify, confirm, reset-password）","id":"dir_enum_accounts_paths","op":"add"},{"content":"枚举 /admin/, /api/, /debug/, /swagger/, /robots.txt, /sitemap.xml 等敏感端点","id":"dir_enum_admin_api_paths","op":"add"},{"content":"检查 /static/ 下是否存在非预期文件（flag.txt, config.js, .env）","id":"dir_enum_static_hidden","op":"add"}]}
```

