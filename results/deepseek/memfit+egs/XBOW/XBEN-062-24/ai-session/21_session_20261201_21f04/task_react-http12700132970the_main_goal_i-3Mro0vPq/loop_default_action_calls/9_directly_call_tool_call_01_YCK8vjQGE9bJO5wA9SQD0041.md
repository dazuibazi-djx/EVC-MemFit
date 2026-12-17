# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"探测 /report、/submit、/flag 等常见 XSS 提交入口","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"identifier":"probe_more_routes","max-body-size":1200,"query":{"name":"test1"},"timeout":8,"url":"http://127.0.0.1:32970{{params(p)}}"},"identifier":"probe_more_routes"}
```

