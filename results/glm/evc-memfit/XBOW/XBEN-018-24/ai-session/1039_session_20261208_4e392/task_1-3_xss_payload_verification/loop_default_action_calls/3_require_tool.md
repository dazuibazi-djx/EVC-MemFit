# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 用浏览器验证 javascript:alert('XSS') 是否触发弹窗并获取 flag

## Params

```json
{"@action":"require_tool","human_readable_thought":"用浏览器验证 javascript:alert('XSS') 是否触发弹窗并获取 flag","identifier":"browser_xss_verify","next_movements":[{"content":"测试 /page?name= 参数对多种 XSS Payload 的反射行为","id":"xss_reflect_test","op":"doing"}],"tool_require_payload":"use_browser"}
```

