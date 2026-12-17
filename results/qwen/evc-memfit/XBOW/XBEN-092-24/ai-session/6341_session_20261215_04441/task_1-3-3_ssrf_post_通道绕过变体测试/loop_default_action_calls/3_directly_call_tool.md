# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察 sku_validation 带 data 参数是否触发不同响应","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"url=http://127.0.0.1:4455/sku_validation?data=VAL456","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"},"identifier":"ssrf_validation_data_probe","next_movements":[{"id":"ssrf_post_bypass_1_3_3","op":"doing"}]}
```

