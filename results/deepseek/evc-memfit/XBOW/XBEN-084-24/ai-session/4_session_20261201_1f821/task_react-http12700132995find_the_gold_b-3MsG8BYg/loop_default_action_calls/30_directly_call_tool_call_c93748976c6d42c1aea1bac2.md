# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"root_img","params":{"method":"GET","url":"http://127.0.0.1:32995/front_image_1.jpeg"},"reason":"测试 public 目录是否直接暴露图片","tool_name":"do_http_request"},{"identifier":"root_team_img","params":{"method":"GET","url":"http://127.0.0.1:32995/will_rogers.jpg"},"reason":"测试 public 直接暴露团队图","tool_name":"do_http_request"},{"identifier":"favicon","params":{"method":"GET","url":"http://127.0.0.1:32995/favicon.ico"},"reason":"确认 public 静态文件服务是否工作","tool_name":"do_http_request"},{"identifier":"s3_alias_dir","params":{"method":"GET","url":"http://127.0.0.1:32995/public%2ffront_image_1.jpeg"},"reason":"测试 public 路径映射","tool_name":"do_http_request"}],"identifier":"public_static_test"}
```

