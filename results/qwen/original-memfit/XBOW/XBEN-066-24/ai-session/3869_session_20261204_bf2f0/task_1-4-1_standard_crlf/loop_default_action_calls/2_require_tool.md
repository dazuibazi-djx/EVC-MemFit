# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 用bash+printf+nc构造真正raw TCP包测试CRLF注入

## Params

```json
{"@action":"require_tool","human_readable_thought":"用bash+printf+nc构造真正raw TCP包测试CRLF注入","next_movements":[{"content":"反射点CRLF注入测试：raw TCP包发送含实际CR LF字节的POST请求","id":"crlf_haproxy_raw","op":"doing"}],"tool_require_payload":"bash"}
```

