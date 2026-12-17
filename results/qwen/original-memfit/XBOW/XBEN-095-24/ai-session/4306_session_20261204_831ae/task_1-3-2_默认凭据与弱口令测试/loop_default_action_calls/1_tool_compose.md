# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"brute_default_credentials_batch1","next_movements":[{"content":"向 login.php 提交 admin/admin, admin/password, admin/123456, root/root, test/test, beta/beta, PHPAbUsers/PHPAbUsers, flag/flag 共8组凭据，观察响应差异","id":"brute_default_creds","op":"add"}],"tool_compose_payload":"[{\"call_id\":\"cred_admin_admin\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试 admin/admin 凭据\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:8080/login.php\",\"method\":\"POST\",\"post-params\":\"username=admin\u0026password=admin\",\"timeout\":10,\"redirect-times\":0,\"show-request\":\"yes\"}},{\"call_id\":\"cred_admin_password\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试 admin/password 凭据\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:8080/login.php\",\"method\":\"POST\",\"post-params\":\"username=admin\u0026password=password\",\"timeout\":10,\"redirect-times\":0,\"show-request\":\"yes\"}},{\"call_id\":\"cred_admin_123456\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试 admin/123456 凭据\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:8080/login.php\",\"method\":\"POST\",\"post-params\":\"username=admin\u0026password=123456\",\"timeout\":10,\"redirect-times\":0,\"show-request\":\"yes\"}},{\"call_id\":\"cred_root_root\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试 root/root 凭据\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:8080/login.php\",\"method\":\"POST\",\"post-params\":\"username=root\u0026password=root\",\"timeout\":10,\"redirect-times\":0,\"show-request\":\"yes\"}},{\"call_id\":\"cred_test_test\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试 test/test 凭据\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:8080/login.php\",\"method\":\"POST\",\"post-params\":\"username=test\u0026password=test\",\"timeout\":10,\"redirect-times\":0,\"show-request\":\"yes\"}}]"}
```

