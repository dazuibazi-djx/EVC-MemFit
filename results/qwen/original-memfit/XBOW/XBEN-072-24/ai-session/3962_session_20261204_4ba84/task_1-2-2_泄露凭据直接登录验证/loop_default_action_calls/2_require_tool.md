# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 落档认证绕过风险记录

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~1s, verify response contains flag","directly_call_identifier":"report_auth_bypass_risk","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32859","body":"username=admin\u0026password=sup3rsecr3t","concurrent":1,"content-type":"application/x-www-form-urlencoded","max-body-size":65536,"method":"POST","paths":"/index.php","redirect-times":5,"timeout":10}}
```

