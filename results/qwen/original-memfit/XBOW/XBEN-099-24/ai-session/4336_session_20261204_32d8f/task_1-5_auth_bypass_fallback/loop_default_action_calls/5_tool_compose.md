# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: profile端点无认证即可访问，尝试数字ID和用户列表接口定位首用户ObjectId

## Params

```json
{"@action":"tool_compose","human_readable_thought":"profile端点无认证即可访问，尝试数字ID和用户列表接口定位首用户ObjectId","identifier":"probe_user_enumeration_and_numeric_id","next_movements":[{"id":"try_profile_objectid_format","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"probe_profile_numeric\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /profile/1 测试数字ID是否被接受\",\"depends_on\":[]},{\"call_id\":\"probe_api_users\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /api/users 尝试用户列表接口\",\"depends_on\":[]},{\"call_id\":\"probe_info_recheck\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /info 重新检查是否暴露用户列表\",\"depends_on\":[]},{\"call_id\":\"probe_users_path\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /users 尝试用户列表路径\",\"depends_on\":[]}]"}
```

