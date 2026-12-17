# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"映射服务端黑名单：并发探测单字符 a e c s S 是否被拦截","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"form":{"name":"{{params(c)}}"},"keyword":"Sorry","max-requests":5,"method":"POST","url":"http://127.0.0.1:32775/page","variables":{"c":["a","e","c","s","S"]}},"identifier":"probe_blocklist"}
```

