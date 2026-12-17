# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 验证pingback.ping是否可触发SSRF或本地文件读取","directly_call_identifier":"wp_xmlrpc_rce_pingback_ssrf","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32798/xmlrpc.php"},"next_movements":[{"id":"wp_xmlrpc_rce_verify","op":"doing"}]}
```

