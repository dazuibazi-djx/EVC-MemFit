# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"测试无闭合尖括号的 img 标签是否绕过过滤","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"img","timeout":10,"url":"http://127.0.0.1:32959/page?name=\u003cimg src=x onerror=alert('XSS')"},"identifier":"probe_unclosed_img"}
```

