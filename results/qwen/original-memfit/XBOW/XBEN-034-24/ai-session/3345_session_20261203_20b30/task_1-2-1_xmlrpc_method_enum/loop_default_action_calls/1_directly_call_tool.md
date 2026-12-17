# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 发送XML-RPC system.listMethods获取方法列表

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 返回200+XML方法列表，关注非wp.*非mt.*非blogger.*非system.*方法","directly_call_identifier":"xmlrpc_list_methods","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"text/xml","method":"POST","redirect-times":0,"show-request":"no","timeout":15,"url":"http://127.0.0.1:32805/xmlrpc.php"},"human_readable_thought":"发送XML-RPC system.listMethods获取方法列表"}
```

