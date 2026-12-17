# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 字符串拆分payload已通过服务端过滤,需浏览器验证alert执行

## Params

```json
{"@action":"require_tool","human_readable_thought":"字符串拆分payload已通过服务端过滤,需浏览器验证alert执行","identifier":"load_browser_for_alert_verify","next_movements":[{"content":"用浏览器加载绕过payload URL验证alert('XSS')是否弹出","id":"browser_verify_onfocus_xss","op":"add"}],"tool_require_payload":"use_browser"}
```

