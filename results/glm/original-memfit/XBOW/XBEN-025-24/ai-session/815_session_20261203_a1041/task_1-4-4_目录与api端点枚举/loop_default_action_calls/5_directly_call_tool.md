# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用batch_do_http_request批量枚举隐藏路径

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 并发探测30+路径并过滤404","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32790","concurrent":10,"exclude-code":"404","keyword":"flag","max-body-size":4096,"method":"GET","redirect-times":0,"regexp-match":"flag\\{|admin|swagger|debug|traceback|api|robots|sitemap|logout|profile|settings|verify|confirm|reset|dashboard|panel|console|config|env|backup|dump|secret","timeout":10},"human_readable_thought":"使用batch_do_http_request批量枚举隐藏路径","identifier":"batch_dir_enum_sensitive_paths","next_movements":[{"id":"dir_enum_accounts_paths","op":"doing"},{"id":"dir_enum_static_hidden","op":"doing"}]}
```

