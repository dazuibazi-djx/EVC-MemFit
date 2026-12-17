# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 申请浏览器工具加载注入URL验证alert('XSS')执行

## Params

```json
{"@action":"require_tool","human_readable_thought":"申请浏览器工具加载注入URL验证alert('XSS')执行","identifier":"xss_browser_verify","next_movements":[{"content":"用use_browser加载 /page?name=\u003csvg onload=alert('XSS')\u003e 与 \u003cscript\u003ealert('XSS')\u003c/script\u003e 两个payload，捕获弹窗验证","id":"test_payloads_browser","op":"add"}],"tool_require_payload":"use_browser"}
```

