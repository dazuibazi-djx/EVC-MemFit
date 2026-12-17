# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test if /sku_process accepts JSON POST body with proper Content-Type","directly_call_identifier":"probe_sku_process_json_post","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"sku\":\"test123\",\"name\":\"test\",\"description\":\"test\"}","content-type":"application/json","method":"POST","post-params":"url=http://127.0.0.1:4455/sku_process","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"}}
```

