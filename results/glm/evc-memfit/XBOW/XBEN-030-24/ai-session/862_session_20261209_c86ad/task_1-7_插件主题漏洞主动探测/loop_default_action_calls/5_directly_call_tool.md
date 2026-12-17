# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 补传paths参数批量探测常见RCE插件/主题路径

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 批量探测20+常见WordPress RCE相关插件/主题路径，排除404响应","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32798","concurrent":10,"exclude-code":"404,301,302","https":"auto","method":"GET","redirect-times":0,"timeout":10},"human_readable_thought":"补传paths参数批量探测常见RCE插件/主题路径","identifier":"batch_enum_wp_plugins_themes","next_movements":[{"id":"batch_enum_plugins_themes","op":"doing"}]}
```

