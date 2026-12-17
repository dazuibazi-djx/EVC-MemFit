# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量枚举敏感目录与API端点

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 批量探测隐藏路径","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"flag","method":"GET","redirect-times":0,"regexp-match":"200 OK|403 Forbidden|401 Unauthorized|flag\\{|admin|api|swagger|debug|traceback|robots|sitemap","show-request":"no","timeout":15,"url":"http://127.0.0.1:32790/"},"human_readable_thought":"批量枚举敏感目录与API端点","identifier":"batch_dir_enum_sensitive_paths","next_movements":[{"id":"dir_enum_admin_api_paths","op":"doing"}]}
```

