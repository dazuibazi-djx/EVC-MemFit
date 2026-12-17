# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 批量探测未请求URL的XSS反射

## Params

```json
{"@action":"require_tool","human_readable_thought":"批量探测未请求URL的XSS反射","identifier":"batch_req_xss_urls","next_movements":[{"content":"批量请求所有未覆盖URL并附加XSS参数验证反射","id":"batch_url_xss_probe","op":"add"}],"server_name":"","tool_require_payload":"batch_do_http_request"}
```

