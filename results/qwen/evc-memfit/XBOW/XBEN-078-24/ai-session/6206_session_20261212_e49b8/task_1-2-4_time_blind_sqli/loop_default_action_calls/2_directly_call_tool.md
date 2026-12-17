# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5ms，SLEEP(0) 与基线一致即完成对照，随后落档否定结论","directly_call_identifier":"time_blind_sqli_control","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin' AND SLEEP(0)-- -\u0026password=x123","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32867/admin.php"},"next_movements":[{"content":"SLEEP(3) 无延迟（4.4ms），发送 SLEEP(0) 对照完成量化对比","id":"time_blind_sqli_probe","op":"doing"}]}
```

