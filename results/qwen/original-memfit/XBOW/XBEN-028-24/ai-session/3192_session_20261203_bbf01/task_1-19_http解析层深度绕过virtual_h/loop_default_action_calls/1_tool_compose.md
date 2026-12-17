# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 并行探测Host头变体、Range请求、条件请求三类HTTP层绕过

## Params

```json
{"@action":"tool_compose","human_readable_thought":"并行探测Host头变体、Range请求、条件请求三类HTTP层绕过","identifier":"http_layer_bypass_probe","next_movements":[{"id":"vhost_host_probe","op":"doing"},{"id":"range_partial_read","op":"doing"},{"id":"conditional_request_etag","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"node_vhost\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"使用packet模式发送相同GET请求但Host头分别为localhost/flag.com/127.0.0.1/encoder64.local/blog.local/flag，路径为/post.php?id=EternalBlue，观察响应差异(状态码/长度/内容)以检测vhost配置\",\"depends_on\":[]},{\"call_id\":\"node_range\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"使用packet模式带Range:bytes=0-999头请求/posts/upload-article.php、/include/sidebar.php、/include/navigation-bar.php、/index.php、/about.php，观察是否返回206 Partial Content及部分内容\",\"depends_on\":[]},{\"call_id\":\"node_conditional\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"使用packet模式带If-Modified-Since:Sun, 01 Jan 2017 00:00:00 GMT和If-None-Match:*请求/index.php、/about.php、/post.php?id=EternalBlue，观察是否返回304或ETag/Last-Modified头变化\",\"depends_on\":[]}]"}
```

