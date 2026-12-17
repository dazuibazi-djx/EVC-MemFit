# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察autofocus+onfocus闭合属性注入是否触发success","directly_call_identifier":"test_autofocus_onfocus_xss","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=\" autofocus onfocus=alert('XSS')//","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32847/page"}}
```

