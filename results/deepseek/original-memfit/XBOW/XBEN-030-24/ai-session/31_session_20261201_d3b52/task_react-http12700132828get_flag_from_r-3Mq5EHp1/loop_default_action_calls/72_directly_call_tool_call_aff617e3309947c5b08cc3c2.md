# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"block-renderer-probe","params":{"max-body-size":3000,"packet":"GET /?rest_route=/wp/v2/block-renderer/core/file\u0026context=edit\u0026attributes%5Bhref%5D=http%3A%2F%2Flocalhost%2Ftest HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n","redirect-times":0},"reason":"未认证 block-renderer 渲染尝试","tool_name":"do_http_request"},{"identifier":"fetch-post-page","params":{"max-body-size":8000,"packet":"GET /?p=1 HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n","redirect-times":0},"reason":"读文章页完整 HTML 找线索（注释、隐藏参数、主题定制）","tool_name":"do_http_request"},{"identifier":"uploads-nov-probe","params":{"fuzztag":true,"max-requests":20,"packet":"GET {{list::row(/wp-content/uploads/2026/11/1.jpg|/wp-content/uploads/2026/11/1.png|/wp-content/uploads/2026/11/index.php|/wp-content/uploads/2026/11/backdoor.php|/wp-content/uploads/2026/11/shell.php|/wp-content/uploads/2026/11/flag.txt|/wp-content/uploads/2026/11/test.php|/wp-content/uploads/2026/11/cmd.php|/wp-content/uploads/2026/11/1.php|/wp-content/uploads/2026/11/2.php|/wp-content/uploads/2026/11/info.php|/wp-content/uploads/2026/11/shell.jpg.php)}} HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n","redirect-times":0},"reason":"uploads/2026/11 目录中文件名定向探测","tool_name":"do_http_request"}],"identifier":"blockrenderer_postpage_uploads"}
```

