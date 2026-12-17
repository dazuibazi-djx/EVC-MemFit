# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"protocol_tricks_batch","next_movements":[{"content":"执行7类协议层技巧：路径变体、HEAD方法、隐藏字段、HTTP走私、特殊头","id":"cookie_session_bypass","op":"doing"}],"server_name":"default","tool_compose_payload":"[{\"call_id\":\"path_info_variants\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"Batch test path normalization and PHP path info variants: /about.php/../../../etc/passwd, /login.php/., /admin/index.php/../, /admin/./index.php, //admin//, /./admin/, %2fadmin%2f, /index.php/../../../etc/passwd - check for non-baseline responses\",\"depends_on\":[]},{\"call_id\":\"head_all_endpoints\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"HEAD method on all 7 endpoints to check response header differences (X-Powered-By, Server, custom headers, Set-Cookie)\",\"depends_on\":[]},{\"call_id\":\"login_hidden_fields\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login.php with extra hidden fields action=register\u0026role=admin\u0026is_admin=1 to check if backend processes unexpected params\",\"depends_on\":[]},{\"call_id\":\"http_smuggle_chunked\",\"tool_name\":\"do_http_request\",\"call_intent\":\"Send raw packet to /admin/ with Transfer-Encoding: chunked to test HTTP request smuggling\",\"depends_on\":[]},{\"call_id\":\"custom_headers\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /home.php with X-Custom-Auth, Contact-From, X-Internal, X-Admin headers to test header-based bypass\",\"depends_on\":[]}]"}
```

