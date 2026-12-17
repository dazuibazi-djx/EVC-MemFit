# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 执行错误探测payload检查SQL回显

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, success when response contains SQL syntax error or differs from baseline; if same as baseline, error-based injection unlikely","directly_call_identifier":"sqli_error_probe_admin_quote","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"username=admin'\u0026password=","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32841/index.php"},"human_readable_thought":"执行错误探测payload检查SQL回显","identifier":"sqli_error_probe_admin_quote","next_movements":[{"id":"exec_error_probe_payload","op":"doing"}],"server_name":""}
```

