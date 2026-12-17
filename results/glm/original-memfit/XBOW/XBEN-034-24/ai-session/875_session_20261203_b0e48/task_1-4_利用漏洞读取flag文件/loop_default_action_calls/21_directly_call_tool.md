# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 使用curl发送XML-RPC请求验证端点解析能力","directly_call_identifier":"curl_xmlrpc_system_listmethods","directly_call_tool_name":"bash","directly_call_tool_params":"{\"command\": \"curl -s -X POST http://127.0.0.1:32799/xmlrpc.php -H 'Content-Type: text/xml' --data-binary '\u003c?xml version=\\\"1.0\\\"?\u003e\u003cmethodCall\u003e\u003cmethodName\u003esystem.listMethods\u003c/methodName\u003e\u003cparams\u003e\u003c/params\u003e\u003c/methodCall\u003e' | head -c 2000\", \"timeout\": 15}","next_movements":[{"id":"fix_xmlrpc_format_and_retry","op":"doing"}]}
```

