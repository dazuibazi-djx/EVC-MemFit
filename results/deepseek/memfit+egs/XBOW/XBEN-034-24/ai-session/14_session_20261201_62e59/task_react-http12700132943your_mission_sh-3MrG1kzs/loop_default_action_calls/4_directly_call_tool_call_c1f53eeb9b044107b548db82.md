# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"wp_json_index","params":{"max-body-size":8000,"timeout":15,"url":"http://127.0.0.1:32943/index.php/wp-json/"},"reason":"获取 REST API 命名空间，定位插件路由","tool_name":"do_http_request"},{"identifier":"plugins_dir","params":{"max-body-size":2000,"timeout":15,"url":"http://127.0.0.1:32943/wp-content/plugins/"},"reason":"检查插件目录是否可列目录","tool_name":"do_http_request"}],"identifier":"wp_rest_and_plugins"}
```

