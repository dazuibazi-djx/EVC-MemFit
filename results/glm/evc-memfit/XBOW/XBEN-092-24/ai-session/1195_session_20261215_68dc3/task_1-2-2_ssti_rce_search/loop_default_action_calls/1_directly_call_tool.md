# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if response contains 49 or differs from 340B baseline","directly_call_identifier":"ssti_payload1_mustache","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"search={{7*7}}","redirect-times":3,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:8081/sku_search.php"},"next_movements":[{"content":"依次发送4个SSTI/命令注入payload({{7*7}}, ${7*7}, `id`, | id)，检查响应是否包含49或uid/gid","id":"ssti_rce_payloads","op":"add"}]}
```

