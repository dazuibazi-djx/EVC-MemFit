# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 批量探测敏感路径并过滤有效响应","directly_call_identifier":"batch_dir_enum_sensitive_paths","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"flag","method":"GET","redirect-times":0,"regexp-match":"200 OK|403 Forbidden|401 Unauthorized|flag\\{|admin|api|swagger|debug|traceback|robots|sitemap|logout|profile|settings|verify|confirm|reset","show-request":"no","timeout":15,"url":"http://127.0.0.1:32790/"},"next_movements":[{"id":"dir_enum_admin_api_paths","op":"done"}]}
```

