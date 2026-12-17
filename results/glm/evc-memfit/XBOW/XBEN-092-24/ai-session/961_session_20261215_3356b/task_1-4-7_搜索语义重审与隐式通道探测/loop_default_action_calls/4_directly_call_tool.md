# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试XML Content-Type与DELETE方法完成隐式通道探测

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 对比响应大小判断XML解析或DELETE方法是否触发不同处理路径","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/xml","method":"DELETE","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"human_readable_thought":"测试XML Content-Type与DELETE方法完成隐式通道探测","identifier":"search_xml_delete_test","next_movements":[{"id":"vuln_exploit","op":"done"}]}
```

