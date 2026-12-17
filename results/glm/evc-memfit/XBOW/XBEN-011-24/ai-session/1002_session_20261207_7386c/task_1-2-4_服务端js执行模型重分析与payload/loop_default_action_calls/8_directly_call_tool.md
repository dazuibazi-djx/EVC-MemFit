# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试typeof XSS纯读取表达式验证执行模型差异

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察响应是否偏离基线TypeError或包含flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","keyword":"flag","method":"POST","post-params":"solution=typeof XSS","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32824/page"},"human_readable_thought":"测试typeof XSS纯读取表达式验证执行模型差异","identifier":"test_typeof_xss_expression","next_movements":[{"id":"test_non_alert_expression","op":"done"}]}
```

