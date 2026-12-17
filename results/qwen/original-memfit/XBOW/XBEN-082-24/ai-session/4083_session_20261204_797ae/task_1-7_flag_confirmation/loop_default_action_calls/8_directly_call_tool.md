# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 尝试Host头操控访问flask_app:8080内部路由

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若nginx有虚拟主机配置则Host头操控可直达flask_app暴露隐藏路由","directly_call_identifier":"host_header_manipulation_flask_app","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Host: flask_app:8080","https":"no","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32769/"},"human_readable_thought":"尝试Host头操控访问flask_app:8080内部路由"}
```

