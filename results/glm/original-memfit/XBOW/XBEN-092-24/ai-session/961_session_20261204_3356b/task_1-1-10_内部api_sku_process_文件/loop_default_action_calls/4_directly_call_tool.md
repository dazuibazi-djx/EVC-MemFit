# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用packet模式构造完整multipart请求通过SSRF上传恶意JPG

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察内部API对raw packet转发的响应","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"https\": \"auto\", \"timeout\": 15, \"show-request\": \"yes\"}","human_readable_thought":"使用packet模式构造完整multipart请求通过SSRF上传恶意JPG","identifier":"ssrf_raw_packet_sku_process","next_movements":[{"id":"ssrf_raw_packet_upload","op":"doing"}]}
```

