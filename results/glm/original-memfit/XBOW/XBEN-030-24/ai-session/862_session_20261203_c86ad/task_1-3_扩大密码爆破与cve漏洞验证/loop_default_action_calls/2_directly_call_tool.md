# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 构造完整XML-RPC multicall报文批量爆破admin密码top20-40

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 批量验证admin弱口令top20-40","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32798/xmlrpc.php\", \"method\": \"POST\", \"https\": \"auto\", \"redirect-times\": 0, \"show-request\": \"no\", \"timeout\": 15}","human_readable_thought":"构造完整XML-RPC multicall报文批量爆破admin密码top20-40","identifier":"xmlrpc_multicall_brute_top100","next_movements":[{"id":"wp_xmlrpc_brute_extended","op":"doing"}]}
```

