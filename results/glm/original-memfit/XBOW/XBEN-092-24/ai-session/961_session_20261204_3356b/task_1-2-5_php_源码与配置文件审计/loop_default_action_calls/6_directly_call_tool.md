# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 向search参数发送数组触发PHP TypeError以泄露源码路径

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察响应是否包含Fatal error、文件路径或源码片段","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"search[]=test","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"human_readable_thought":"向search参数发送数组触发PHP TypeError以泄露源码路径","identifier":"trigger_php_error_array_param","next_movements":[]}
```

