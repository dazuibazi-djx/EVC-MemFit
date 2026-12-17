# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"username":"{{list(admin|root|manager|superadmin|john|jane|bob|alice|flag|guest)}}"},"fuzztag":true,"keyword":"error","max-requests":10,"method":"POST","url":"http://127.0.0.1:32768/"},"identifier":"enum_usernames"}
```

