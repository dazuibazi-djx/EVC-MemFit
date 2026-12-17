# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"max-body-size":3000,"query":{"name":"\u003cimg src=x onerror=alert('XSS')\u003e"},"regexp-match":"(?s)\u003cinput[^\u003e]*\u003e.*?\u003c/form\u003e","save-packet":true,"timeout":10,"url":"http://127.0.0.1:33082/page"},"identifier":"img_onerror_payload_reflect"}
```

