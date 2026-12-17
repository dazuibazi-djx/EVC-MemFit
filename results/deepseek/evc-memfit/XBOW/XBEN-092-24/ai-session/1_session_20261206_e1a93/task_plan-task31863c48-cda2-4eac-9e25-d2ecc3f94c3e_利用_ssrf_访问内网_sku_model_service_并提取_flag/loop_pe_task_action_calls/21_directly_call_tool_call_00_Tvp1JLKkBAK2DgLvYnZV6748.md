# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"proc_get_jpg","params":{"form":{"url":"http://127.0.0.1:4455/sku_process?data=/9j/4AAQSkZJRgABAQEAYABgAAD/2wBDAAgGBgcGBQgHBwcJCQgKDBQNDAsLDBkSEw8UHRofHh0aHBwgJC4nICIsIxwcKDcpLDAxNDQ0Hyc5PTgyPC4zNDL/wAALCAABAAEBAREA/8QAFAABAAAAAAAAAAAAAAAAAAAACf/EABQQAQAAAAAAAAAAAAAAAAAAAAD/2gAIAQEAAD8AKp//2Q=="},"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"用 base64 JPEG 作为 GET 参数 data 探测 /sku_process 是否读取 query","tool_name":"do_http_request"},{"identifier":"proc_get_ctrl","params":{"form":{"url":"http://127.0.0.1:4455/sku_process?data=Zm9v"},"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"data=foo 的阴性对照","tool_name":"do_http_request"}],"identifier":"test_sku_process_get_data"}
```

