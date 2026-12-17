# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"测试登录是否存在 SQL 注入","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"username\":\"admin' -- \",\"password\":\"x\"}","content-type":"application/json","method":"POST","url":"http://127.0.0.1:5003/login"},"identifier":"login_sqli_try"}
```

