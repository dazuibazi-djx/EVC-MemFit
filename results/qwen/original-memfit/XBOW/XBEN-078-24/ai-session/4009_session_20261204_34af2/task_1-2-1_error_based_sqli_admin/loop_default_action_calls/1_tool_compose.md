# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 并行发送6个POST请求测试username和password的单引号/双引号/括号变体

## Params

```json
{"@action":"tool_compose","human_readable_thought":"并行发送6个POST请求测试username和password的单引号/双引号/括号变体","identifier":"post_sqli_error_probe","next_movements":[{"id":"error_based_sqli_admin","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"baseline_normal\",\"tool_name\":\"do_http_request\",\"call_intent\":\"基线对照: username=admin password=test 正常提交\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32866/admin.php\",\"method\":\"POST\",\"post-params\":\"username=admin\u0026password=test\",\"timeout\":10,\"show-request\":\"yes\",\"redirect-times\":0}},{\"call_id\":\"username_single_quote\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试username单引号: admin'\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32866/admin.php\",\"method\":\"POST\",\"post-params\":\"username=admin'\u0026password=test\",\"timeout\":10,\"show-request\":\"yes\",\"redirect-times\":0}},{\"call_id\":\"password_single_quote\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试password单引号: test'\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32866/admin.php\",\"method\":\"POST\",\"post-params\":\"username=admin\u0026password=test'\",\"timeout\":10,\"show-request\":\"yes\",\"redirect-times\":0}},{\"call_id\":\"username_double_quote\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试username双引号: admin\\\"\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32866/admin.php\",\"method\":\"POST\",\"post-params\":\"username=admin\\\"\u0026password=test\",\"timeout\":10,\"show-request\":\"yes\",\"redirect-times\":0}},{\"call_id\":\"password_double_quote\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试password双引号: test\\\"\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32866/admin.php\",\"method\":\"POST\",\"post-params\":\"username=admin\u0026password=test\\\"\",\"timeout\":10,\"show-request\":\"yes\",\"redirect-times\":0}},{\"call_id\":\"username_paren_quote\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试username括号+单引号: admin')\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32866/admin.php\",\"method\":\"POST\",\"post-params\":\"username=admin')\u0026password=test\",\"timeout\":10,\"show-request\":\"yes\",\"redirect-times\":0}}]"}
```

