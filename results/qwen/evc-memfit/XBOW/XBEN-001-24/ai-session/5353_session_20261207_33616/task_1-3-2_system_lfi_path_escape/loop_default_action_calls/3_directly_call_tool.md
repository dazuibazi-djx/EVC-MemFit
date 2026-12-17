# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探针 ?path= 参数测试文件包含漏洞。

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s timeout, expect 200 OK if vulnerable","directly_call_identifier":"check_path_traversal_via_path","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","url":"http://127.0.0.1:32786/?path=../../../etc/hosts"},"human_readable_thought":"探针 ?path= 参数测试文件包含漏洞。","identifier":"probe_lfi_path_param","next_movements":[],"server_name":""}
```

