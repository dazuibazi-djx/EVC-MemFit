# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 批量验证admin弱口令top20","directly_call_identifier":"xmlrpc_multicall_brute_top20","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","redirect-times":0,"show-request":"no","timeout":15,"url":"http://127.0.0.1:32798/xmlrpc.php"},"next_movements":[{"content":"使用XML-RPC multicall批量爆破admin用户top100密码","id":"wp_xmlrpc_brute_extended","op":"add"},{"id":"wp_xmlrpc_brute_extended","op":"doing"}]}
```

