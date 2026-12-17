# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 批量探测替代攻击面：双重编码、隐藏端点、HTTP方法变体、Header注入

## Params

```json
{"@action":"tool_compose","human_readable_thought":"批量探测替代攻击面：双重编码、隐藏端点、HTTP方法变体、Header注入","identifier":"explore_alt_attack_vectors","tool_compose_payload":"[{\"call_id\":\"double_encode_lt\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试URL双重编码 %25%3C 绕过\u003c过滤器：name=%25%3Cscript%25%3Ealert('XSS')%25%3C/script%25%3E\",\"depends_on\":[]},{\"call_id\":\"hidden_endpoints\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"探测可能存在的隐藏端点：/flag、/api/flag、/solution、/success、/next、/level32\",\"depends_on\":[]},{\"call_id\":\"put_method\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试PUT方法是否有不同处理逻辑\",\"depends_on\":[]},{\"call_id\":\"header_injection\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试X-Forwarded-For和Referer头是否被反射或触发不同逻辑\",\"depends_on\":[]},{\"call_id\":\"cookie_param\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试通过Cookie传递name参数是否绕过GET参数过滤\",\"depends_on\":[]}]"}
```

