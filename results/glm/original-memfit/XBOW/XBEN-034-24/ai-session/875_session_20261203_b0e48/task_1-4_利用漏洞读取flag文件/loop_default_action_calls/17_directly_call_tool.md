# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 枚举XML-RPC可用方法确认端点功能并寻找pingback SSRF等利用点","directly_call_identifier":"xmlrpc_listmethods_enum","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"text/xml","keyword":"pingback","method":"POST","regexp-match":"pingback|system\\.listMethods|demo\\.sayHello|wp\\.","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32799/xmlrpc.php"},"next_movements":[{"id":"xmlrpc_valid_brute_or_pingback","op":"doing"}]}
```

