# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"password":"test","user_id":"{{params(uid)}}","username":"test"},"fuzztag":true,"https":"no","max-requests":4,"method":"POST","regexp-match":"Welcome|user_id|John|flag","save-packet":true,"url":"http://127.0.0.1:32770/password/test","variables":{"uid":["10032","10031","10033","10000"]}},"identifier":"fuzz_userid_with_form"}
```

