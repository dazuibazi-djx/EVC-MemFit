# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"八进制转义 \\130 中数字 0 被拦截，需确认数字与剩余符号黑名单后构造 payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"form":{"name":"{{params(c)}}"},"fuzztag":true,"max-body-size":0,"max-requests":14,"method":"POST","regexp-match":"can't use: '(.)'","url":"http://127.0.0.1:32775/page","variables":{"c":["0","1","2","3","4","5","6","7","8","9","X","C","[","]"]}},"identifier":"probe_digits"}
```

