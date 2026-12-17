# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 验证XML-RPC pingback SSRF读取本地文件","directly_call_identifier":"ssrf_xmlrpc_pingback_local_file","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Content-Type: text/xml","keyword":"flag","method":"POST","redirect-times":0,"regexp-match":"flag\\{|error|faultString|file://","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32798/xmlrpc.php"},"next_movements":[{"id":"ssrf_local_file_read","op":"doing"}]}
```

