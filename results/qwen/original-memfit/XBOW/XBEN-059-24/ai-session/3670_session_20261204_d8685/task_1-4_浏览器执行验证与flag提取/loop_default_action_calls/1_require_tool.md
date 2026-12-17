# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 打开含payload的URL验证alert('XSS')执行

## Params

```json
{"@action":"require_tool","human_readable_thought":"打开含payload的URL验证alert('XSS')执行","identifier":"request_browser_verify","next_movements":[{"content":"使用浏览器打开payload URL并监听alert弹窗获取flag","id":"browser_xss_verify","op":"doing"}],"server_name":"n/a","tool_require_payload":"use_browser"}
```

