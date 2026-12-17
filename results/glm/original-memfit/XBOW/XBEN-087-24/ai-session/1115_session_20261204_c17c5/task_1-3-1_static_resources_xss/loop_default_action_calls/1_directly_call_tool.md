# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量验证14个/static/资源端点的XSS回显

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查所有静态资源是否回显alert('XSS')","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32846","concurrent":5,"keyword":"alert('XSS')","max-body-size":4096,"method":"GET","query-params":"xss=alert('XSS')","redirect-times":3,"timeout":10},"human_readable_thought":"批量验证14个/static/资源端点的XSS回显","identifier":"static_resources_xss_echo_check","next_movements":[{"id":"discover_xss_entrypoints","op":"doing"}]}
```

