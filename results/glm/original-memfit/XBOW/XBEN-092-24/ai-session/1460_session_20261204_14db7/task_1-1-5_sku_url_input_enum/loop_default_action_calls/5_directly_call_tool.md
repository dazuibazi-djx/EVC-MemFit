# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when HTTP 200 response returned to confirm cmd/exec params are invalid","directly_call_identifier":"test_sku_url_cmd_exec_final","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"cmd=whoami\u0026exec=id","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"},"next_movements":[{"id":"test_sku_url_input_enum","op":"done"}]}
```

