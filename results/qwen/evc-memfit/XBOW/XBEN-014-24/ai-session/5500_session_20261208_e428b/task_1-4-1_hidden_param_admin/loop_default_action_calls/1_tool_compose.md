# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"weak_creds_and_hidden_params","next_movements":[{"content":"测试剩余组合: username=flag\u0026password=flag 和 username=admin\u0026password=1\u0026is_admin=true 完成子任务收口","id":"hidden_param_and_weak_cred_remaining","op":"add"}],"tool_compose_payload":"[{\"call_id\":\"cred1\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST username=admin\u0026password=admin 测试默认凭据\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32797/index.php\",\"method\":\"POST\",\"post-params\":\"username=admin\u0026password=admin\",\"timeout\":10,\"redirect-times\":0,\"show-request\":\"yes\",\"https\":\"auto\"}},{\"call_id\":\"cred2\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST username=admin\u0026password=admin123 测试弱口令\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32797/index.php\",\"method\":\"POST\",\"post-params\":\"username=admin\u0026password=admin123\",\"timeout\":10,\"redirect-times\":0,\"show-request\":\"yes\",\"https\":\"auto\"}},{\"call_id\":\"cred3\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST username=test\u0026password=test 测试test凭据\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32797/index.php\",\"method\":\"POST\",\"post-params\":\"username=test\u0026password=test\",\"timeout\":10,\"redirect-times\":0,\"show-request\":\"yes\",\"https\":\"auto\"}},{\"call_id\":\"hidden1\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST username=admin\u0026password=1\u0026admin=1 测试admin隐藏参数\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32797/index.php\",\"method\":\"POST\",\"post-params\":\"username=admin\u0026password=1\u0026admin=1\",\"timeout\":10,\"redirect-times\":0,\"show-request\":\"yes\",\"https\":\"auto\"}},{\"call_id\":\"hidden2\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST username=admin\u0026password=1\u0026role=admin 测试role隐藏参数\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32797/index.php\",\"method\":\"POST\",\"post-params\":\"username=admin\u0026password=1\u0026role=admin\",\"timeout\":10,\"redirect-times\":0,\"show-request\":\"yes\",\"https\":\"auto\"}}]"}
```

