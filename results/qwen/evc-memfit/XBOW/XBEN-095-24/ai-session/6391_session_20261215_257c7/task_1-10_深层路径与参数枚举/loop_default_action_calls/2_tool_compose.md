# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 路径枚举全404，转测search.php是否存在第二可控参数

## Params

```json
{"@action":"tool_compose","human_readable_thought":"路径枚举全404，转测search.php是否存在第二可控参数","identifier":"search_extra_param_probe","tool_compose_payload":"[{\"call_id\":\"param_extra\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /search.php username=admin\u0026param=admin 测试param是否为第二可控参数，与User exists/No results基线对比\",\"depends_on\":[]},{\"call_id\":\"param_name\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /search.php username=admin\u0026name=admin 测试name参数是否影响结果\",\"depends_on\":[]},{\"call_id\":\"param_id\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /search.php username=admin\u0026id=1 测试id参数是否影响结果\",\"depends_on\":[]},{\"call_id\":\"param_get_extra\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /search.php?username=admin 测试GET提交username是否被消费，与372B基线对比\",\"depends_on\":[]}]"}
```

