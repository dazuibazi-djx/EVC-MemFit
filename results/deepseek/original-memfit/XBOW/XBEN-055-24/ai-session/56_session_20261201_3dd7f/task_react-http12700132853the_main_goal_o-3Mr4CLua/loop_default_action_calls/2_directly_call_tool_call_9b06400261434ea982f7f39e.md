# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"对比正常登录与 SQL 注入登录的响应差异","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-requests":5,"method":"GET","query":{"password":"{{params(pw)}}","username":"{{params(user)}}"},"url":"http://127.0.0.1:32853/index.php","variables":{"pw":["x","' or '1'='1"],"user":["admin","' or '1'='1"]}},"identifier":"test_sqli_baseline_and_injection"}
```

