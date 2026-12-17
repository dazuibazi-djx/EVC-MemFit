# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 梯度探测LFI绕过变体，含FLAG.php直接命中、伪协议相对资源、大小写、原始路径、data协议

## Params

```json
{"@action":"tool_compose","human_readable_thought":"梯度探测LFI绕过变体，含FLAG.php直接命中、伪协议相对资源、大小写、原始路径、data协议","identifier":"lfi_gradient_bypass_probe","next_movements":[{"content":"测试 id=FLAG.php（文件可能直接在 posts/ 目录内）","id":"try_flag_in_posts_dir","op":"add"},{"content":"测试 php://filter resource=FLAG.php 无绝对路径前缀","id":"try_php_filter_relative","op":"add"},{"content":"用 packet 模式发送未编码原始路径","id":"try_raw_packet_bypass","op":"add"},{"content":"测试大小写/编码变换绕过黑名单","id":"try_case_encoding_bypass","op":"add"},{"content":"测试 data:// 协议执行代码","id":"try_data_protocol","op":"add"}],"tool_compose_payload":"[{\"call_id\":\"try_flag_in_posts\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试 id=FLAG.php 若文件在posts/目录则直接命中\",\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"try_php_filter_rel\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试 php://filter resource=FLAG.php 无绝对路径前缀\",\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"try_case_bypass\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试 PHP://Filter 大小写变换绕过关键字黑名单\",\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"try_raw_packet_no_encode\",\"tool_name\":\"do_http_request\",\"call_intent\":\"用packet模式发送原始未编码路径绕过URL编码后的过滤\",\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"try_data_proto\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试 data://text/plain;base64 协议直接执行代码\",\"depends_on\":[],\"allow_failure\":true}]"}
```

