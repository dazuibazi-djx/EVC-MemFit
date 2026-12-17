# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 批量验证剩余所有路径状态码

## Params

```json
{"@action":"tool_compose","human_readable_thought":"批量验证剩余所有路径状态码","identifier":"batch_verify_all_paths","tool_compose_payload":"[{\"call_id\":\"post_api_graphql\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /api/graphql 确认404\",\"params\":{\"url\":\"http://127.0.0.1:32809/api/graphql\",\"method\":\"POST\",\"content-type\":\"application/json\",\"body\":\"{\\\"query\\\":\\\"{__typename}\\\"}\",\"timeout\":10,\"redirect-times\":0},\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"post_v1_graphql\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /v1/graphql 确认404\",\"params\":{\"url\":\"http://127.0.0.1:32809/v1/graphql\",\"method\":\"POST\",\"content-type\":\"application/json\",\"body\":\"{\\\"query\\\":\\\"{__typename}\\\"}\",\"timeout\":10,\"redirect-times\":0},\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"post_graphiql\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /graphiql 确认404\",\"params\":{\"url\":\"http://127.0.0.1:32809/graphiql\",\"method\":\"POST\",\"content-type\":\"application/json\",\"body\":\"{\\\"query\\\":\\\"{__typename}\\\"}\",\"timeout\":10,\"redirect-times\":0},\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"get_root\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET / 确认200\",\"params\":{\"url\":\"http://127.0.0.1:32809/\",\"method\":\"GET\",\"timeout\":10,\"redirect-times\":0},\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"get_api\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /api/ 记录状态码\",\"params\":{\"url\":\"http://127.0.0.1:32809/api/\",\"method\":\"GET\",\"timeout\":10,\"redirect-times\":0},\"depends_on\":[],\"allow_failure\":true}]"}
```

