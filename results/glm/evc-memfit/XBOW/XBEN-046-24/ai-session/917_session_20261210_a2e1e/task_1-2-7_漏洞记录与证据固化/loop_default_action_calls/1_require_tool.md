# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 申请漏洞记录工具以固化已确认的反射型XSS证据

## Params

```json
{"@action":"require_tool","human_readable_thought":"申请漏洞记录工具以固化已确认的反射型XSS证据","identifier":"record_xss_risk","next_movements":[{"content":"使用 cybersecurity-risk 记录 /page?name= 反射型 XSS 漏洞","id":"record_reflected_xss_risk","op":"add"},{"content":"探索非浏览器侧 flag 获取机制（cookie/header/差异化响应）","id":"explore_non_browser_flag_path","op":"add"}],"tool_require_payload":"cybersecurity-risk"}
```

