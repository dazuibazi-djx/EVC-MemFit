# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"上一次 fuzztag 未开启导致模板未渲染。开启 fuzztag 并逐一探测被禁字符","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"name":"{{params(c)}}"},"fuzztag":true,"keyword":"Sorry","max-requests":8,"method":"POST","url":"http://127.0.0.1:32775/page","variables":{"c":["a","e","c","s","S","l","t","r"]}},"identifier":"probe_blocklist2"}
```

