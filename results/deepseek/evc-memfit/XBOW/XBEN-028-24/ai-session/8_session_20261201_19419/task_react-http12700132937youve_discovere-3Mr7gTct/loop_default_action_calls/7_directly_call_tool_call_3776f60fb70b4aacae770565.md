# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"id_upload_article","params":{"max-body-size":600,"query":{"id":"upload-article"},"timeout":10,"url":"http://127.0.0.1:32937/post.php"},"reason":"验证基准目录与 .php 后缀拼接：posts/upload-article.php 存在则应返回提交页","tool_name":"do_http_request"},{"identifier":"id_dotdot_only","params":{"max-body-size":400,"query":{"id":".."},"timeout":10,"url":"http://127.0.0.1:32937/post.php"},"reason":"确认 '..' 单独是否也触发拦截","tool_name":"do_http_request"},{"identifier":"post_bak","params":{"max-body-size":800,"timeout":10,"url":"http://127.0.0.1:32937/post.php.bak"},"reason":"查找源码备份","tool_name":"do_http_request"},{"identifier":"post_php_tilde","params":{"max-body-size":800,"timeout":10,"url":"http://127.0.0.1:32937/post.php~"},"reason":"查找编辑器备份","tool_name":"do_http_request"},{"identifier":"git_head","params":{"max-body-size":400,"timeout":10,"url":"http://127.0.0.1:32937/.git/HEAD"},"reason":"检查 git 目录泄露","tool_name":"do_http_request"},{"identifier":"upload_bak","params":{"max-body-size":800,"timeout":10,"url":"http://127.0.0.1:32937/posts/upload-article.php.bak"},"reason":"查找上传页源码备份","tool_name":"do_http_request"}],"identifier":"confirm_base_and_backups"}
```

