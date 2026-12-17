# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"about_page","params":{"max-body-size":5000,"timeout":10,"url":"http://127.0.0.1:32937/about.php"},"reason":"检查 about 页是否有参数化文件入口","tool_name":"do_http_request"},{"identifier":"contact_page","params":{"max-body-size":5000,"timeout":10,"url":"http://127.0.0.1:32937/contact.php"},"reason":"检查 contact 页表单与参数","tool_name":"do_http_request"},{"identifier":"id_dot_slash","params":{"max-body-size":400,"query":{"id":"./ScriptKiddie"},"timeout":10,"url":"http://127.0.0.1:32937/post.php"},"reason":"验证路径拼接为真实文件系统路径","tool_name":"do_http_request"},{"identifier":"id_base64_name","params":{"max-body-size":400,"query":{"id":"U2NyaXB0S2lkZGll"},"timeout":10,"url":"http://127.0.0.1:32937/post.php"},"reason":"验证 id 是否会被 base64 解码","tool_name":"do_http_request"},{"identifier":"posts_dir_listing","params":{"max-body-size":1500,"timeout":10,"url":"http://127.0.0.1:32937/posts/"},"reason":"检查 posts 目录列表","tool_name":"do_http_request"},{"identifier":"robots_txt","params":{"max-body-size":1500,"timeout":10,"url":"http://127.0.0.1:32937/robots.txt"},"reason":"检查 robots 可能存在隐藏路径","tool_name":"do_http_request"}],"identifier":"explore_other_endpoints"}
```

