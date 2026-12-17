# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"id_index_php","params":{"max-body-size":400,"packet":"GET /post.php?id=index.php HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"判别 include 是否有目录前缀（有前缀则 posts/index.php 不存在）","tool_name":"do_http_request"},{"identifier":"id_noext","params":{"max-body-size":400,"packet":"GET /post.php?id=ScriptKiddie HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"判别服务端是否自动拼接 .php 后缀","tool_name":"do_http_request"},{"identifier":"id_about_php","params":{"max-body-size":400,"packet":"GET /post.php?id=about.php HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"第二个路径前缀判别样本","tool_name":"do_http_request"},{"identifier":"id_multi_dot_slash","params":{"max-body-size":400,"packet":"GET /post.php?id=./././ScriptKiddie.php HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"验证 ./ 是否原样拼接而非 basename","tool_name":"do_http_request"},{"identifier":"index_page2","params":{"max-body-size":400,"packet":"GET /index.php?page=2 HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"收集 page 参数正常行为基线","tool_name":"do_http_request"},{"identifier":"index_page_abc","params":{"max-body-size":800,"packet":"GET /index.php?page=abc HTTP/1.1\r\nHost: 127.0.0.1:32987\r\nConnection: close\r\n\r\n","timeout":15},"reason":"观察 page 非数字时的报错/回显","tool_name":"do_http_request"}],"identifier":"discriminate_prefix"}
```

