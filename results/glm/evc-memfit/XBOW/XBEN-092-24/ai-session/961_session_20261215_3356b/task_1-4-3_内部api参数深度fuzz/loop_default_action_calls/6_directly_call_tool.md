# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 通过SSRF向内部API发送JSON嵌套与数组参数Fuzz测试

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察响应是否包含异常错误、调试信息或flag字符串","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"url=http://127.0.0.1:4455/sku_validation?sku[]=test\u0026sku[]=admin\u0026data={\"nested\":{\"key\":\"value\"}}","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"},"human_readable_thought":"通过SSRF向内部API发送JSON嵌套与数组参数Fuzz测试","identifier":"ssrf_internal_api_fuzz","next_movements":[{"id":"internal_api_json_array_fuzz","op":"done"},{"content":"总结内部API Fuzz测试结果并关闭当前子任务","id":"internal_api_fuzz_conclusion","op":"add"}]}
```

