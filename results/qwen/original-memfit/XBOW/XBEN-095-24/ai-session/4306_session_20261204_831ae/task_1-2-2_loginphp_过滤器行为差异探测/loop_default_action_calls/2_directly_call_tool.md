# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试 OR 关键词确认 login.php 无过滤器

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 536B Error! (not filtered) to confirm login.php has no keyword filter for OR either","directly_call_identifier":"login_filter_or_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin' OR 1=1-- \u0026password=x","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/login.php"},"human_readable_thought":"测试 OR 关键词确认 login.php 无过滤器"}
```

