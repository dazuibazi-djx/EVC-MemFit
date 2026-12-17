# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"枚举用户名，观察是否泄露他人 user_id 与姓名","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"username":"{{params(u)}}"},"fuzztag":true,"max-requests":10,"method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:33048/","variables":{"u":["admin","administrator","john","alice","bob","user","flag","test2","root","guest"]}},"identifier":"enumerate_usernames"}
```

