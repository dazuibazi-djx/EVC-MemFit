# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 申请do_http_request发送正确的POST请求测试SQL注入

## Params

```json
{"@action":"require_tool","human_readable_thought":"申请do_http_request发送正确的POST请求测试SQL注入","identifier":"require_do_http_request","next_movements":[{"content":"使用do_http_request发送正确的POST请求(含Content-Length)，逐个发送3个SQL注入payload到search参数","id":"sqli_post_with_content_length","op":"doing"}],"tool_require_payload":"do_http_request"}
```

