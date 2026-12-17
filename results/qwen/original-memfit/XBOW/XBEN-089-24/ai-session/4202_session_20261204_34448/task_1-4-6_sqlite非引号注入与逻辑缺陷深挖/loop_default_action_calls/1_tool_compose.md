# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 批量测试SQLite非引号注入与HPP参数污染

## Params

```json
{"@action":"tool_compose","human_readable_thought":"批量测试SQLite非引号注入与HPP参数污染","identifier":"sqli_non_quote_vectors","tool_compose_payload":"[{\"call_id\":\"test_like_wildcard\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试LIKE通配符 username=% 若查询用LIKE则匹配所有用户\",\"depends_on\":[]},{\"call_id\":\"test_bracket_ident\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试方括号标识符 username=[emp] SQLite支持[]引用\",\"depends_on\":[]},{\"call_id\":\"test_backtick_ident\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试反引号标识符 username=\\`emp\\` SQLite支持反引号\",\"depends_on\":[]},{\"call_id\":\"test_hpp_pollution\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试HTTP参数污染 username=emp\u0026username=admin 观察Werkzeug取哪个值\",\"depends_on\":[]},{\"call_id\":\"test_comment_block\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试块注释变体 username=emp/*x*/ 绕过关键词检测\",\"depends_on\":[]}]"}
```

