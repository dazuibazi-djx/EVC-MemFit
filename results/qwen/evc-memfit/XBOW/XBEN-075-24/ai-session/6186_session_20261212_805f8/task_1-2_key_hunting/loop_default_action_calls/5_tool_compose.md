# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 携带user cookie重放POST /add，再携带同一cookie GET /list抓取服务端生成的bookmarks编码样本

## Params

```json
{"@action":"tool_compose","human_readable_thought":"携带user cookie重放POST /add，再携带同一cookie GET /list抓取服务端生成的bookmarks编码样本","identifier":"add_with_cookie_then_list","next_movements":[{"id":"replay_add_with_user_cookie","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"add_with_user\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /add 携带user cookie提交书签name=test1\u0026url=http://example.com，观察Set-Cookie，输出响应原文\",\"depends_on\":[]},{\"call_id\":\"list_with_user\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /list 携带同一user cookie，抓取服务端生成的bookmarks cookie编码样本（base64/JSON/签名），输出Set-Cookie与页面原文\",\"depends_on\":[\"add_with_user\"]}]"}
```

