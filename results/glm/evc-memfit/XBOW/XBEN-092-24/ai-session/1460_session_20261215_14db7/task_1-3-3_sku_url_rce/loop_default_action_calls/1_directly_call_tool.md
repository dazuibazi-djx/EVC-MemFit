# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when HTTP 200 returned; check response body for phpinfo output or command execution results","directly_call_identifier":"test_sku_url_php_code_exec_payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"url=%3C%3Fphp%20phpinfo()%3B%20%3F%3E","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"}}
```

