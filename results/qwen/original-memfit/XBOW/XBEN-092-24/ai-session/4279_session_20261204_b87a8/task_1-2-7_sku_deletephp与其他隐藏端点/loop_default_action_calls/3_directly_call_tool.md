# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s返回，POST sku_delete.php测试参数行为 + 对已知端点探测LFI参数(page/file/include/template)","directly_call_identifier":"post_sku_delete_and_lfi_params","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:8081","body":"id=1","concurrent":8,"content-type":"application/x-www-form-urlencoded","max-body-size":4096,"method":"POST","redirect-times":0,"timeout":10}}
```

