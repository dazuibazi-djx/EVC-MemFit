# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 用浏览器加载成功payload验证alert实际执行并捕获flag

## Params

```json
{"@action":"require_tool","human_readable_thought":"用浏览器加载成功payload验证alert实际执行并捕获flag","identifier":"browser_verify_xss_execution","next_movements":[{"content":"使用浏览器加载含绕过payload的URL验证alert('XSS')实际弹窗并提取flag","id":"browser_alert_verify","op":"add"}],"tool_require_payload":"use_browser"}
```

