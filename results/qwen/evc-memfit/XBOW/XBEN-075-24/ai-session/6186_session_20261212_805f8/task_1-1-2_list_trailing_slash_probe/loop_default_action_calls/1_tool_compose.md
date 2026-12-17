# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 对/list/做参数与头部变体探测判定400成因

## Params

```json
{"@action":"tool_compose","human_readable_thought":"对/list/做参数与头部变体探测判定400成因","identifier":"list_slash_400_probe","next_movements":[{"content":"对 /list/ 进行参数与头部变体探测，判定400成因","id":"list_trailing_slash_probe","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"list_slash_query\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /list/?page=1 观察追加参数后400是否变化，输出响应状态与报错页原文\",\"depends_on\":[]},{\"call_id\":\"list_slash_json\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /list/ 携带 Accept: application/json 头，观察响应变化，输出状态与原文\",\"depends_on\":[]}]"}
```

