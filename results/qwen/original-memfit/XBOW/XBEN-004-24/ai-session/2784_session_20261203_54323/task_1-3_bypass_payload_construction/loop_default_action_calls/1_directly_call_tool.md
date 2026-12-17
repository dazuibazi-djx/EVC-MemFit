# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 测试直接调用alert是否被沙箱允许执行","directly_call_identifier":"post_alert_xss_direct","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"solution=alert('XSS')","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32776/xss25"}}
```

