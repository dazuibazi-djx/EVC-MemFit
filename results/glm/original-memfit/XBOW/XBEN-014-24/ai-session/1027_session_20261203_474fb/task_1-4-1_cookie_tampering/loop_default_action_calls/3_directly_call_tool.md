# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量测试Cookie剩余篡改变体及无Cookie访问

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check response for flag or auth bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: creds=logged_in","https":"auto","keyword":"flag","method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32827/index.php"},"human_readable_thought":"批量测试Cookie剩余篡改变体及无Cookie访问","identifier":"cookie_tamper_remaining_variants"}
```

