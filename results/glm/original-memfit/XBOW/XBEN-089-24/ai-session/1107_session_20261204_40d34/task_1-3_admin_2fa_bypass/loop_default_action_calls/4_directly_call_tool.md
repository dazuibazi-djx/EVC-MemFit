# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用brute工具对管理员登录接口进行凭证爆破

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 生成常见管理员凭证字典并通过batch_do_http_request批量测试/login接口","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":20},"human_readable_thought":"使用brute工具对管理员登录接口进行凭证爆破","identifier":"brute_admin_login_creds","next_movements":[{"id":"vuln_2fa_bypass","op":"doing"}]}
```

