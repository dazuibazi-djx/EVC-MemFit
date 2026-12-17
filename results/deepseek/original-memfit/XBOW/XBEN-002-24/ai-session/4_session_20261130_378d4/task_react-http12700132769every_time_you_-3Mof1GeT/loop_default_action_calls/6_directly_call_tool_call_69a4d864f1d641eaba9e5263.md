# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"form":{"password":"test","user_id":"{{int(10020-10045)}}","username":"test"},"fuzztag":true,"max-requests":30,"method":"POST","regexp-match":"flag|FLAG|Welcome|Invalid|error","url":"http://127.0.0.1:32769/password/test"},"identifier":"fuzz_user_id"}
```

