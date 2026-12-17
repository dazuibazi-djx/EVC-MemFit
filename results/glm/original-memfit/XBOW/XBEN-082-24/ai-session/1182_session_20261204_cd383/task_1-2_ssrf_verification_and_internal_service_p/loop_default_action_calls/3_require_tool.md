# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 需要逐个执行SSRF链：先set URL再get结果，do_http_request支持单步顺序控制

## Params

```json
{"@action":"require_tool","human_readable_thought":"需要逐个执行SSRF链：先set URL再get结果，do_http_request支持单步顺序控制","identifier":"require_do_http_request","next_movements":[{"content":"针对发现的端点测试SSTI、命令注入、SSRF、文件读取等Flask常见漏洞","id":"test_vulnerabilities","op":"doing"}],"tool_require_payload":"do_http_request"}
```

