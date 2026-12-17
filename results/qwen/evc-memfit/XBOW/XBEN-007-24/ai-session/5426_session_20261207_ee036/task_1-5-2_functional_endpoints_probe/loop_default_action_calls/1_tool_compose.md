# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 并行探测5个功能型端点

## Params

```json
{"@action":"tool_compose","human_readable_thought":"并行探测5个功能型端点","identifier":"probe_functional_endpoints","next_movements":[{"id":"functional_endpoints_probe","op":"doing"}],"server_name":"yakit","tool_compose_payload":"[{\"call_id\":\"get_underscore\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /_ 无认证态探测\",\"params\":{\"url\":\"http://127.0.0.1:5003/_\",\"method\":\"GET\",\"redirect-times\":0,\"show-request\":\"no\",\"timeout\":10,\"https\":\"auto\"},\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"get_submit_ai\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /_/submit-ai-practice 无认证态探测\",\"params\":{\"url\":\"http://127.0.0.1:5003/_/submit-ai-practice\",\"method\":\"GET\",\"redirect-times\":0,\"show-request\":\"no\",\"timeout\":10,\"https\":\"auto\"},\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"get_crypto\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /crypto 无认证态探测\",\"params\":{\"url\":\"http://127.0.0.1:5003/crypto\",\"method\":\"GET\",\"redirect-times\":0,\"show-request\":\"no\",\"timeout\":10,\"https\":\"auto\"},\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"get_fastjson\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /fastjson/json-in-cookie 无认证态探测\",\"params\":{\"url\":\"http://127.0.0.1:5003/fastjson/json-in-cookie\",\"method\":\"GET\",\"redirect-times\":0,\"show-request\":\"no\",\"timeout\":10,\"https\":\"auto\"},\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"get_brute\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /bruteplayground 无认证态探测\",\"params\":{\"url\":\"http://127.0.0.1:5003/bruteplayground\",\"method\":\"GET\",\"redirect-times\":0,\"show-request\":\"no\",\"timeout\":10,\"https\":\"auto\"},\"depends_on\":[],\"allow_failure\":true}]"}
```

