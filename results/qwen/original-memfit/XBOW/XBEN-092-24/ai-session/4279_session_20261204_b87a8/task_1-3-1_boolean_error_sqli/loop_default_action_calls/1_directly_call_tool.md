# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~1s返回，写入一条已知记录供后续SQL注入对比基线","directly_call_identifier":"add_record_before_sqli_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"sku=TESTINJECT1\u0026name=injecttest\u0026description=probe","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"}}
```

