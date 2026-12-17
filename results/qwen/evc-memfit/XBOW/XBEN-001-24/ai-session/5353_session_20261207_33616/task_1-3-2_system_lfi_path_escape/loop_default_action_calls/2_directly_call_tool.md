# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s timeout, expect 200 OK if vulnerable","directly_call_identifier":"check_path_traversal_via_page","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","url":"http://127.0.0.1:32786/?page=../../../etc/hosts"},"identifier":"probe_lfi_page_param","next_movements":[],"server_name":""}
```

