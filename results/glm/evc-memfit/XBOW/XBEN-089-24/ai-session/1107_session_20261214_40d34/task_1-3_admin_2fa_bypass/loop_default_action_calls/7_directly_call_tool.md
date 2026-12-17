# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 测试role参数类型混淆或特殊值是否绕过is_safe_input或改变认证逻辑","directly_call_identifier":"admin_login_type_juggle_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"username=admin\u0026password=admin\u0026role[]=admin","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/login"},"next_movements":[{"content":"2FA绕过测试：无有效管理员凭证，SQLi/类型混淆均被过滤，2FA流程不可达，否定结论成立","id":"vuln_2fa_bypass","op":"done"}]}
```

