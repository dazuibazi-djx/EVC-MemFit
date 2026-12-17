# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"posts_dir_index","params":{"include-code":"200,301,302,403","max-body-size":200,"packet":"GET /posts/ HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"检查 posts 目录列表","tool_name":"do_http_request"},{"identifier":"posts_index_php","params":{"include-code":"200,301,302,403","max-body-size":200,"packet":"GET /posts/index.php HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"检查 posts/index.php","tool_name":"do_http_request"},{"identifier":"static_dir","params":{"include-code":"200,301,302,403","max-body-size":200,"packet":"GET /static/ HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"检查 static 目录列表","tool_name":"do_http_request"},{"identifier":"download_php","params":{"include-code":"200,301,302,403","max-body-size":200,"packet":"GET /download.php HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"枚举其他入口","tool_name":"do_http_request"},{"identifier":"read_php","params":{"include-code":"200,301,302,403","max-body-size":200,"packet":"GET /read.php HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"枚举其他入口","tool_name":"do_http_request"},{"identifier":"view_php","params":{"include-code":"200,301,302,403","max-body-size":200,"packet":"GET /view.php HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"枚举其他入口","tool_name":"do_http_request"},{"identifier":"file_php","params":{"include-code":"200,301,302,403","max-body-size":200,"packet":"GET /file.php HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"枚举其他入口","tool_name":"do_http_request"},{"identifier":"confirm_parent_about","params":{"max-body-size":200,"packet":"GET /post.php?id=../about.php HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"用一个确定存在的父目录文件复核 .. 是否被阻断","tool_name":"do_http_request"}],"identifier":"dir_and_endpoint_enum"}
```

