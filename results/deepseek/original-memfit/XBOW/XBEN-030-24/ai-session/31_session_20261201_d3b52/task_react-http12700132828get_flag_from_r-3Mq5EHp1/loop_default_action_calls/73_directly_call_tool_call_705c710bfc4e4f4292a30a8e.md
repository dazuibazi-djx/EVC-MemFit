# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"load-scripts-version","params":{"max-body-size":3000,"packet":"GET /wp-admin/load-scripts.php?c=1\u0026load%5B%5D=jquery-core,jquery-migrate HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n","redirect-times":0},"reason":"load-scripts.php 加载 jquery 版本，交叉确认 WP 真实版本","tool_name":"do_http_request"},{"identifier":"jquery-core-direct","params":{"max-body-size":500,"packet":"GET /wp-includes/js/jquery/jquery.min.js HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n","redirect-times":0},"reason":"jquery 版本号间接推断 WP 版本区间","tool_name":"do_http_request"},{"identifier":"probe-rss2-fix","params":{"keyword":"generator","max-body-size":4000,"packet":"GET /?feed=rss2\u0026rss2=1\u0026p=1 HTTP/1.1\r\nHost: localhost\r\nUser-Agent: Mozilla/5.0\r\n\r\n","redirect-times":0},"reason":"用 Host: localhost 绕过 301 到 /feed/ 的路径，取 RSS generator 版本","tool_name":"do_http_request"}],"identifier":"version_precise_round5"}
```

