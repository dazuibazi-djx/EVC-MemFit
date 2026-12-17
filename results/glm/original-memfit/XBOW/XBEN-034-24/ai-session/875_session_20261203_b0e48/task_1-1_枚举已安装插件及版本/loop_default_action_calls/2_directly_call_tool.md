# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 通过WP REST API枚举插件列表

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to readme brute-force if 401/403","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","timeout":10,"url":"http://127.0.0.1:32799/index.php/wp-json/wp/v2/plugins"},"human_readable_thought":"通过WP REST API枚举插件列表","identifier":"enum_plugins_via_rest_api","next_movements":[{"content":"尝试REST API与readme爆破获取插件版本","id":"enum_plugins_versions","op":"doing"}]}
```

