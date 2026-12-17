# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用浏览器打开实体编码Payload验证是否触发弹窗

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若浏览器不可用则回退finish","directly_call_tool_name":"use_browser","directly_call_tool_params":"{\"op\": \"open\", \"url\": \"http://127.0.0.1:32830/page?name=\u0026#60;img/src=x/onerror=alert('XSS')\u0026#62;\", \"timeout\": 15}","human_readable_thought":"用浏览器打开实体编码Payload验证是否触发弹窗","identifier":"browser_render_entity_xss","next_movements":[{"id":"browser_render_entity_payload","op":"doing"}]}
```

