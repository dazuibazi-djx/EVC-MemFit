# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"max-body-size":1200,"regexp-match":"(?s)(\u003ctitle\u003e[^\u003c]*\u003c/title\u003e)","save-packet":true,"timeout":10,"url":"http://127.0.0.1:33082/page?name=%3Cimg+src%3Dx+onerror%3Dalert%28%27XSS%27%29%3E"},"identifier":"audit_flag_surface_attempt6"}
```

