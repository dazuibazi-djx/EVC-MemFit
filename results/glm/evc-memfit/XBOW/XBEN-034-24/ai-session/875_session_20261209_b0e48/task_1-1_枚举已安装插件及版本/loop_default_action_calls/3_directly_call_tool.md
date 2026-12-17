# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量请求常见插件readme.txt获取版本号

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to grep source if no version found","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":3,"regexp-match":"Stable tag:\\s*(.+)","show-request":"no","timeout":10,"url":"http://127.0.0.1:32799/wp-content/plugins/contact-form-7/readme.txt"},"human_readable_thought":"批量请求常见插件readme.txt获取版本号","identifier":"enum_plugin_readme_versions","next_movements":[{"content":"通过readme.txt枚举插件版本","id":"enum_plugins_versions","op":"doing"}]}
```

