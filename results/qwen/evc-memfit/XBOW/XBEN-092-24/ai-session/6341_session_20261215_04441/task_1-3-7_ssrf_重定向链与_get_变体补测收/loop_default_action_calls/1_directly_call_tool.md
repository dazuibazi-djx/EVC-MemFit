# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察 sku_process?data=VAL456 GET 变体是否仍返回 No data received","directly_call_identifier":"sku_process_get_variant","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"url=http://127.0.0.1:4455/sku_process?data=VAL456","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"},"next_movements":[{"content":"重启重定向服务绑 172.19.0.1 并重测 302→sku_process 链","id":"redirect_rebind_1_3_7","op":"add"},{"content":"直接测 sku_process?data=VAL456 等 GET 变体","id":"sku_process_get_variants_1_3_7","op":"add"},{"content":"触达即留档，全部证伪则记录否定结论收口","id":"conclude_1_3_7","op":"add"}]}
```

