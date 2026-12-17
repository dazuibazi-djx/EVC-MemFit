# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 从wp-json完整路由中提取非核心命名空间以发现插件","directly_call_identifier":"wp_json_routes_plugin_discovery","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32805","concurrent":1,"delay-seconds":0,"https":"auto","max-body-size":200000,"method":"GET","paths":"\u003c|TOOL_PARAM_paths_[current-nonce]|\u003e\n/index.php/wp-json/\n\u003c|TOOL_PARAM_paths_END_[current-nonce]|\u003e","redirect-times":3,"regexp-match":"\"namespace\":\"[^\"]+\"","timeout":10}}
```

