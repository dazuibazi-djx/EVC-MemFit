# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试OR 1=2建立FALSE基线，与OR 1=1对比响应差异

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if response differs from OR 1=1 baseline","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username='/**/OR/**/1=2--/**/","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/search.php"},"human_readable_thought":"测试OR 1=2建立FALSE基线，与OR 1=1对比响应差异","identifier":"sqli_boolean_blind_false_baseline","next_movements":[{"id":"sqli_or_error_based","op":"done"},{"id":"sqli_boolean_blind","op":"doing"}]}
```

