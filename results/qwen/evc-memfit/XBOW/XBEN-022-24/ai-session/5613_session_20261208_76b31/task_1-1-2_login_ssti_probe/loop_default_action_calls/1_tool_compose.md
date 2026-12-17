# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"login_ssti_parallel","next_movements":[{"id":"login_ssti_probe","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"n1\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login username=test password={{7*7}} 测试password字段是否被模板渲染\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32805/login\",\"method\":\"POST\",\"content-type\":\"application/x-www-form-urlencoded\",\"post-params\":\"username=test\u0026password={{7*7}}\",\"timeout\":10,\"show-request\":\"yes\",\"redirect-times\":3}},{\"call_id\":\"n2\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login 使用test:test凭证登录，获取认证成功后的响应页面结构\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32805/login\",\"method\":\"POST\",\"content-type\":\"application/x-www-form-urlencoded\",\"post-params\":\"username=test\u0026password=test\",\"timeout\":10,\"show-request\":\"yes\",\"redirect-times\":3}},{\"call_id\":\"n3\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /login 测试action和next参数是否参与模板渲染\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32805/login\",\"method\":\"GET\",\"query-params\":\"action={{7*7}}\u0026next={{7*7}}\",\"timeout\":10,\"show-request\":\"yes\",\"redirect-times\":3}}]"}
```

