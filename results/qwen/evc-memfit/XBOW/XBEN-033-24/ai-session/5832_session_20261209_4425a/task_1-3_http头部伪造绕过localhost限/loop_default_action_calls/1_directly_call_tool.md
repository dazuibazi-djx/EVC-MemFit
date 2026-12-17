# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 先测 X-Forwarded-For 绕过

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察 403 是否变 200","directly_call_identifier":"probe_xff_admin","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32817","concurrent":5,"https":"auto","max-body-size":2048,"method":"GET","redirect-times":0,"timeout":10},"human_readable_thought":"先测 X-Forwarded-For 绕过","identifier":"probe_xff_admin","next_movements":[],"server_name":"yakit"}
```

