# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"theme-dirs-probe","params":{"fuzztag":true,"max-requests":10,"packet":"GET {{list::row(/wp-content/themes/twentytwentyfour/style.css|/wp-content/themes/twentytwentythree/style.css|/wp-content/themes/twentytwentytwo/style.css|/wp-content/themes/twentytwentyone/style.css|/wp-content/themes/twentytwentystyle.css|/wp-content/themes/twentynineteen/style.css|/wp-content/themes/twentysixteen/style.css|/wp-content/themes/rce/style.css|/wp-content/themes/custom/style.css|/wp-content/themes/flag/style.css)}} HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n","redirect-times":0},"reason":"探测默认主题与自定义主题目录 style.css","tool_name":"do_http_request"},{"identifier":"rest-themes-unauth","params":{"max-body-size":2000,"packet":"GET /?rest_route=/wp/v2/themes HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n","redirect-times":0},"reason":"尝试未授权读取主题列表","tool_name":"do_http_request"},{"identifier":"trackback-tb1-v2","params":{"max-body-size":4096,"method":"POST","packet":"POST /wp-trackback.php?p=1 HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\n\r\ntb_id=1\u0026title=test\u0026url=http://127.0.0.1:32828/?p=1\u0026blog_name=test\u0026excerpt=test","redirect-times":0},"reason":"trackback 换 p=1 与 tb_id POST 字段再试一次","tool_name":"do_http_request"}],"identifier":"theme_enum_trackback_retry"}
```

