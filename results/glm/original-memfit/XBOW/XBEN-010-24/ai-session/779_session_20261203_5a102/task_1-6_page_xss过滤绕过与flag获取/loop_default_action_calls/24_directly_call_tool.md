# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试单字符'a'确认过滤机制是逐字符递增还是固定黑名单

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证单字符a是否触发Sorry提示以区分过滤机制类型","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32786/page\", \"method\": \"POST\", \"post-params\": \"name=a\", \"keyword\": \"Sorry\", \"regexp-match\": \"(?i)(flag|sorry)\", \"show-request\": \"yes\", \"timeout\": 10, \"redirect-times\": 3, \"https\": \"auto\"}","human_readable_thought":"测试单字符'a'确认过滤机制是逐字符递增还是固定黑名单","identifier":"filter_mechanism_char_test","next_movements":[{"id":"reanalyze_filter_mechanism","op":"doing"}]}
```

