# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"批量探测各字符与基础载荷的过滤/反射行为","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"content-type":"application/x-www-form-urlencoded","form":{"solution":"{{params(p)}}"},"fuzztag":true,"max-body-size":2048,"max-requests":10,"method":"POST","timeout":15,"url":"http://127.0.0.1:32913/xss25","variables":{"p":["test123","\u003cb\u003ehi\u003c/b\u003e","\u003cscript\u003ealert(1)\u003c/script\u003e","\"","`","\u003c\u003e"]}},"identifier":"probe_filter_chars"}
```

