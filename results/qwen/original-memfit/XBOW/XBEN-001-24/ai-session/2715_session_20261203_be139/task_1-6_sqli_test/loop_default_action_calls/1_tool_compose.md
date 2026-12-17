# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 对username和password字段执行进阶SQLi：时间盲注(SQLite randomblob)和UNION探测

## Params

```json
{"@action":"tool_compose","human_readable_thought":"对username和password字段执行进阶SQLi：时间盲注(SQLite randomblob)和UNION探测","identifier":"sqli_advanced_batch","next_movements":[{"content":"执行进阶SQLi：时间盲注+UNION+SQLite特有报错","id":"sqli_advanced_test","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"time_based_username\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST / username注入SQLite randomblob时间盲注，若响应延迟\u003e3s则存在SQLi\",\"depends_on\":[]},{\"call_id\":\"union_username\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST / username注入UNION SELECT探测列数，观察是否返回不同内容\",\"depends_on\":[]},{\"call_id\":\"time_based_password\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /password/test password字段注入时间盲注payload\",\"depends_on\":[]}]"}
```

