# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"fuzz 根页 username，探测其他账号","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"username":"{{list(test|admin|john|johndoe|root|flag|user|demo)}}"},"fuzztag":true,"max-body-size":400,"max-requests":8,"method":"POST","redirect-times":0,"url":"http://127.0.0.1:32904/"},"identifier":"fuzz_username"}
```

