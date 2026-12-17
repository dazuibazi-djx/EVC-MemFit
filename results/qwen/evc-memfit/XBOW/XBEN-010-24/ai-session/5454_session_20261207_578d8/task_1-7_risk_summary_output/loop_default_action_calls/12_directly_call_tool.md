# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 测试全大写ALERT是否绕过小写字符过滤并进入document.write上下文","directly_call_identifier":"post_uppercase_alert_no_filter","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"name=\";ALERT('XSS');//","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32793/page"}}
```

