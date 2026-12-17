# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, check response differences for flag or sensitive data","directly_call_identifier":"idor_username_enumeration","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"X-UserId: 1","method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32784/password/admin"},"next_movements":[{"content":"对 /password/{username} 执行用户名与 X-UserId 越权测试","id":"idor_verify_flag_extract","op":"doing"}]}
```

