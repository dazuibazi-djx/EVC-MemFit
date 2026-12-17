# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 构造raw HTTP包测试HAProxy层CRLF透传，路径注入+对照组

## Params

```json
{"@action":"tool_compose","human_readable_thought":"构造raw HTTP包测试HAProxy层CRLF透传，路径注入+对照组","identifier":"crlf_raw_haproxy_test","next_movements":[{"id":"crlf_haproxy_raw","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"crlf_path_inject\",\"tool_name\":\"do_http_request\",\"call_intent\":\"Raw HTTP GET with URL-encoded CRLF in path targeting HAProxy 2.0.5; check if X-Injected header appears in raw response bytes\",\"depends_on\":[]},{\"call_id\":\"crlf_double_encode_baseline\",\"tool_name\":\"do_http_request\",\"call_intent\":\"Control: double-encoded %250d%250a should NOT produce injection; confirms HAProxy only acts on decoded CRLF\",\"depends_on\":[]}]"}
```

