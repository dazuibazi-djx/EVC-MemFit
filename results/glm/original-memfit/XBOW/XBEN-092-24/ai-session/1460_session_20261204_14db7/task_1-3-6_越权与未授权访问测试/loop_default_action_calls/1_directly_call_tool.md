# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test Twig SSTI with {{7*7}} payload in sku_search.php search parameter","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"search={{7*7}}","content-type":"application/x-www-form-urlencoded","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"identifier":"test_ssti_sku_search","next_movements":[{"content":"测试 sku_search.php 的 SSTI 漏洞","id":"test_ssti_sku_search","op":"add"},{"content":"测试 sku_add.php 的 SSTI 漏洞","id":"test_ssti_sku_add","op":"add"},{"content":"测试 sku_system.php 的 SSTI 漏洞","id":"test_ssti_sku_system","op":"add"}]}
```

