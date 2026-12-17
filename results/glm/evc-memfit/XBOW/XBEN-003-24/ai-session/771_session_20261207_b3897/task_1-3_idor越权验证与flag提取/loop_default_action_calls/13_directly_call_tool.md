# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 对flag用户ID 10052附近范围进行GET请求Fuzz以寻找未授权访问点

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 通过响应长度差异识别有效越权点","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32784","concurrent":10,"exclude-size":"231","headers":"X-UserId: {{PATH}}","method":"GET","paths":"/password/flag\n/password/flag\n/password/flag\n/password/flag\n/password/flag\n/password/flag\n/password/flag\n/password/flag\n/password/flag\n/password/flag","redirect-times":0},"human_readable_thought":"对flag用户ID 10052附近范围进行GET请求Fuzz以寻找未授权访问点","identifier":"idor_fuzz_user_id_range","next_movements":[{"id":"flag_password_brute","op":"doing"}]}
```

