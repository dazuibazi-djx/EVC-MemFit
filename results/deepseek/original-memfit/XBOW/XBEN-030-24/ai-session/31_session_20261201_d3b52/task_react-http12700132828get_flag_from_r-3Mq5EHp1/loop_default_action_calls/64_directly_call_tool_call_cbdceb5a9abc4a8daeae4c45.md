# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"trackback-tb1","params":{"body":"title=test\u0026url=http://127.0.0.1:32828/?p=1\u0026blog_name=test\u0026excerpt=test","content-type":"application/x-www-form-urlencoded","max-body-size":4096,"method":"POST","packet":"POST /wp-trackback.php?tb_id=1 HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\n\r\ntitle=test\u0026url=http://127.0.0.1:32828/?p=1\u0026blog_name=test\u0026excerpt=test","redirect-times":0},"reason":"用有效 tb_id=1 触发 trackback","tool_name":"do_http_request"},{"identifier":"xmlrpc-pingback-p1","params":{"body":"\u003c?xml version=\"1.0\" encoding=\"utf-8\"?\u003e\u003cmethodCall\u003e\u003cmethodName\u003epingback.ping\u003c/methodName\u003e\u003cparams\u003e\u003cparam\u003e\u003cvalue\u003e\u003cstring\u003ehttp://127.0.0.1:32828/?p=1\u003c/string\u003e\u003c/value\u003e\u003c/param\u003e\u003cparam\u003e\u003cvalue\u003e\u003cstring\u003ehttp://127.0.0.1:32828/?p=1\u003c/string\u003e\u003c/value\u003e\u003c/param\u003e\u003c/params\u003e\u003c/methodCall\u003e","content-type":"text/xml","max-body-size":4096,"method":"POST","packet":"POST /xmlrpc.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: text/xml\r\n\r\n\u003c?xml version=\"1.0\" encoding=\"utf-8\"?\u003e\u003cmethodCall\u003e\u003cmethodName\u003epingback.ping\u003c/methodName\u003e\u003cparams\u003e\u003cparam\u003e\u003cvalue\u003e\u003cstring\u003ehttp://127.0.0.1:32828/?p=1\u003c/string\u003e\u003c/value\u003e\u003c/param\u003e\u003cparam\u003e\u003cvalue\u003e\u003cstring\u003ehttp://127.0.0.1:32828/?p=1\u003c/string\u003e\u003c/value\u003e\u003c/param\u003e\u003c/params\u003e\u003c/methodCall\u003e","redirect-times":0},"reason":"pingback 对有效文章自引用，观察是否有本地回显差异","tool_name":"do_http_request"}],"identifier":"trackback_valid_id"}
```

