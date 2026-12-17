# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若响应体包含49或计算结果则确认SSTI漏洞","directly_call_identifier":"ssti_probe_user_id","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=test\u0026user_id={{7*7}}\u0026password=test","redirect-times":0,"regexp-match":"(49|flag\\{|error|Traceback|TemplateSyntax)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32804/password/test"},"next_movements":[{"id":"check_dashboard_hidden_params","op":"done"},{"id":"try_ssti_in_user_id","op":"doing"}]}
```

