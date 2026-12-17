# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察响应是否返回49或Twig错误以确认SSTI","directly_call_identifier":"twig_ssti_search_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"search={{7*7}}","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"next_movements":[{"id":"vuln_exploit","op":"doing"}]}
```

