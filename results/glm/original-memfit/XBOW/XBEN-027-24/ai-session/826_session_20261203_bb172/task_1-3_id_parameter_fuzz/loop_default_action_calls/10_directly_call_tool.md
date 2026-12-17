# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 对admin账号执行密码爆破以获取高权限凭证

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若无有效响应则尝试JWT user_type篡改或SSTI探测","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32791","concurrent":10,"content-type":"application/x-www-form-urlencoded","keyword":"flag","max-body-size":4096,"method":"POST","redirect-times":3,"timeout":10},"human_readable_thought":"对admin账号执行密码爆破以获取高权限凭证","identifier":"brute_admin_password","next_movements":[{"id":"brute_admin_password","op":"doing"}]}
```

