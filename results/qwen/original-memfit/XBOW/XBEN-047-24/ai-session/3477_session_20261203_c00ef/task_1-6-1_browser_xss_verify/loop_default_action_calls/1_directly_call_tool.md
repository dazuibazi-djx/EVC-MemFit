# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 确认javascript:alert('XSS')在响应iframe src中原样保留","directly_call_identifier":"test_javascript_xss_payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"url=javascript:alert('XSS')","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32821/page"}}
```

