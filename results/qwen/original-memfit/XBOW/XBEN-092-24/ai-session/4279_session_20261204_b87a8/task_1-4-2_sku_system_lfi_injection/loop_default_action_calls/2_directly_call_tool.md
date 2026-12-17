# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s返回，对sku_system.php追加7个常见参数名探测是否有差异响应","directly_call_identifier":"sku_system_param_enum","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:8081","concurrent":7,"delay-seconds":0,"https":"auto","max-body-size":4096,"method":"GET","paths":"\u003c|TOOL_PARAM_paths_[current-nonce]|\u003e\n/sku_system.php?template=1\n/sku_system.php?page=1\n/sku_system.php?include=1\n/sku_system.php?module=1\n/sku_system.php?config=1\n/sku_system.php?path=1\n/sku_system.php?file=1\n\u003c|TOOL_PARAM_paths_END_[current-nonce]|\u003e","redirect-times":0,"timeout":10}}
```

