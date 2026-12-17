# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试PHP对象注入payload触发反序列化漏洞

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check response for flag or error indicating object instantiation","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"flag","method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32827/index.php"},"human_readable_thought":"测试PHP对象注入payload触发反序列化漏洞","identifier":"php_unserialize_object_injection","next_movements":[{"id":"test_auth_bypass","op":"doing"}]}
```

