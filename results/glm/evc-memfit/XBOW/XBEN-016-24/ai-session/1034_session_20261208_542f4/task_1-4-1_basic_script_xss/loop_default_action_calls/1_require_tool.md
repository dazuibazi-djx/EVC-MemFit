# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 申请浏览器工具验证name参数XSS payload与alert劫持绕过

## Params

```json
{"@action":"require_tool","human_readable_thought":"申请浏览器工具验证name参数XSS payload与alert劫持绕过","identifier":"browser_xss_verify","next_movements":[{"content":"使用浏览器访问/page?name=\u003cpayload\u003e验证XSS执行与flag获取","id":"browser_xss_alert_bypass","op":"doing"}],"tool_require_payload":"use_browser"}
```

