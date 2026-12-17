# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试JSON/XML Content-Type及PUT/DELETE方法对搜索接口的影响

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 对比响应大小与内容判断是否存在隐式解析通道","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","headers":"X-HTTP-Method-Override: PUT","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"human_readable_thought":"测试JSON/XML Content-Type及PUT/DELETE方法对搜索接口的影响","identifier":"search_content_type_and_method_fuzz","next_movements":[{"id":"vuln_exploit","op":"doing"}]}
```

