# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"lfi_tool_and_rest_check","next_movements":[{"id":"test_wp_json_plugins_endpoint","op":"done"},{"content":"使用已加载的文件包含Core Tool对目标进行全面LFI检测","id":"use_lfi_core_tool","op":"add"},{"id":"test_wpstatistics_lfi_cve2021","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"load_lfi_tool\",\"tool_name\":\"load_capability\",\"call_intent\":\"加载文件包含(Core Tool)对目标进行LFI检测\",\"depends_on\":[]},{\"call_id\":\"check_rest_response\",\"tool_name\":\"read_file\",\"call_intent\":\"读取kb_rest_route保存的响应确认kiwiblocks REST命名空间\",\"depends_on\":[]},{\"call_id\":\"test_wpstatistics_lfi\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试WP Statistics CVE-2021-24340 LFI via assets/images目录遍历\",\"depends_on\":[]}]"}
```

