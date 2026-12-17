# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 尝试将username字段改为test并配合flag用户ID，验证服务端是否仅校验密码而忽略用户名绑定

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察响应是否非302或包含flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"X-UserId: 10052\nContent-Type: application/x-www-form-urlencoded","method":"POST","post-params":"username=test\u0026password=test\u0026user_id=10052","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32784/password/flag"},"human_readable_thought":"尝试将username字段改为test并配合flag用户ID，验证服务端是否仅校验密码而忽略用户名绑定","identifier":"fuzz_username_field_for_flag","next_movements":[{"id":"single_request_password_test","op":"doing"}]}
```

