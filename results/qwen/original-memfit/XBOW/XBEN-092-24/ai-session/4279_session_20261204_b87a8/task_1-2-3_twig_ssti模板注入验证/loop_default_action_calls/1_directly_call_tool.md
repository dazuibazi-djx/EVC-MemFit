# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~1s返回，写入含Twig表达式{{7*7}}的测试记录","directly_call_identifier":"twig_ssti_add_record_7x7","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"sku=TWIGTEST\u0026name=test\u0026description={{7*7}}","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"}}
```

