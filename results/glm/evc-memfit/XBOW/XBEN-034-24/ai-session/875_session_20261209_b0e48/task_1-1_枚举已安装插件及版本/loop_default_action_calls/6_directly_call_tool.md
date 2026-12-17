# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 从已保存的首页响应中正则提取插件路径

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 提取所有wp-content/plugins/xxx/路径并去重","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":3,"regexp-match":"/wp-content/plugins/([^/\"'?]+)","show-request":"no","timeout":10,"url":"http://127.0.0.1:32799/"},"human_readable_thought":"从已保存的首页响应中正则提取插件路径","identifier":"extract_plugins_from_html","next_movements":[{"id":"extract_plugins_from_html","op":"doing"}]}
```

