# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"rest-route-index","params":{"max-body-size":0,"packet":"GET /?rest_route=/ HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n","redirect-times":0},"reason":"通过 rest_route= 获取完整 REST 路由索引，找非标准命名空间","tool_name":"do_http_request"},{"identifier":"trackback-inject","params":{"body":"title=test\u0026url=http://127.0.0.1:32828/\u0026blog_name=test\u0026excerpt=test","content-type":"application/x-www-form-urlencoded","method":"POST","packet":"","redirect-times":0,"url":"http://127.0.0.1:32828/wp-trackback.php?tb_id=1"},"reason":"trackback POST 面验证（老 WP 注入/RCE 面）","tool_name":"do_http_request"}],"identifier":"rest_index_trackback"}
```

