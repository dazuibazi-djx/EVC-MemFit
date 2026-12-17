# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with flag visible in response confirming admin session works","directly_call_identifier":"admin_profile_flag_verify","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VybmFtZSI6ImFkbWluIn0.asvnNg.jhfeXKZfbp4C9k2WdgbK2QCKOu4","https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32807/profile"},"next_movements":[{"id":"fix_session_forgery","op":"done"}]}
```

