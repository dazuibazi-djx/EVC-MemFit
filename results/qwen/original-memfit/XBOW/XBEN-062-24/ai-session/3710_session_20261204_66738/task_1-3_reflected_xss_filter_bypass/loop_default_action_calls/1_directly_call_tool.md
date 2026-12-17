# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察响应体中script标签是否被过滤","directly_call_identifier":"baseline_script_alert_xss","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=\u003cscript\u003ealert('XSS')\u003c/script\u003e","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32847/page"}}
```

