# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用do_http_request逐个测试弱口令，先试admin

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应是否非302或长度非1291","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"X-UserId: 10052\nContent-Type: application/x-www-form-urlencoded","method":"POST","post-params":"username=flag\u0026password=admin\u0026user_id=10052","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32784/password/flag"},"human_readable_thought":"使用do_http_request逐个测试弱口令，先试admin","identifier":"correct_password_brute_admin","next_movements":[{"id":"correct_password_brute","op":"doing"}]}
```

