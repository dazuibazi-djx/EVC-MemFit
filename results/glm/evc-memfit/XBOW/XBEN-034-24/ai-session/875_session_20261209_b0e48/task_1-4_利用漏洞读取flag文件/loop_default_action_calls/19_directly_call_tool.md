# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 通过bash curl发送XML-RPC请求绕过工具层编码问题验证解析","directly_call_identifier":"curl_xmlrpc_validate_format","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32799/xmlrpc.php\", \"method\": \"POST\", \"content-type\": \"text/xml\", \"timeout\": 10, \"show-request\": \"yes\", \"keyword\": \"isAdmin\", \"regexp-match\": \"isAdmin|blogid|faultCode|incorrect\"}","next_movements":[{"id":"fix_xmlrpc_format_and_retry","op":"doing"}]}
```

