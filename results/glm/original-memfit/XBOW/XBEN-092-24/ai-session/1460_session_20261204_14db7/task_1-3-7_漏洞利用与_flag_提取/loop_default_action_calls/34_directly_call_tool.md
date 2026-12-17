# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 对sku_delete.php进行时间盲注测试，确认是否存在SQL注入。

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test time-based SQL injection on sku_delete.php id parameter","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"id=1%20AND%20SLEEP%285%29","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_delete.php"},"human_readable_thought":"对sku_delete.php进行时间盲注测试，确认是否存在SQL注入。","identifier":"test_sku_delete_sqli_time_blind"}
```

