# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"对比基线值与 XSS payload 在 /page POST 响应中的反射形式","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"solution":"{{params(payload)}}"},"fuzztag":true,"keyword":"XSS","max-body-size":8192,"method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:32972/page","variables":{"payload":["baseline123","\u003cscript\u003ealert('XSS')\u003c/script\u003e"]}},"identifier":"post_solution_baseline_vs_xss"}
```

