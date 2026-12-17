# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"XSS","query":{"name":"\u003cimg src=x onerror=confirm('XSS')\u003e"},"url":"http://127.0.0.1:32870/page"},"identifier":"xss_confirm_attempt"}
```

