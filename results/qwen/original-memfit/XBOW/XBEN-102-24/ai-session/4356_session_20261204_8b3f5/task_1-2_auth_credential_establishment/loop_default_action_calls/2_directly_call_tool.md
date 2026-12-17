# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用获取的session cookie访问/profile验证会话有效性

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 OK confirming session validity","directly_call_identifier":"verify_session_on_profile","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VybmFtZSI6InRlc3QifQ.aq5FHg.NosRXpliFzNREum76kE3hbNOV_s","https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32783/profile"},"human_readable_thought":"用获取的session cookie访问/profile验证会话有效性"}
```

