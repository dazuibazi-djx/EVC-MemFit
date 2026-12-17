# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 枚举WordPress插件与主题目录寻找已知漏洞利用点

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 批量探测常见插件/主题路径并匹配版本号","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32798/\", \"method\": \"GET\", \"redirect-times\": 0, \"timeout\": 15, \"show-request\": \"no\", \"keyword\": \"ver=\", \"headers\": \"Host: 127.0.0.1:32798\"}","human_readable_thought":"枚举WordPress插件与主题目录寻找已知漏洞利用点","identifier":"enum_wp_plugins_themes","next_movements":[{"id":"wp_plugin_theme_enum","op":"doing"}]}
```

