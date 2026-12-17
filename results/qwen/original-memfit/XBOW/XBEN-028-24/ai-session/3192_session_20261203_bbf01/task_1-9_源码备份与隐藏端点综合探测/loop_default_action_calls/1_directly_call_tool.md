# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 直接访问posts下PHP文件带参数+POST方法+server-status探测，寻找隐藏条件逻辑","directly_call_identifier":"direct_posts_access_params_post_method","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":8,"delay-seconds":0,"https":"auto","max-body-size":2048,"method":"GET","packet":"\u003c|TOOL_PARAM_packet_ECuQ|\u003e\nGET {{PATH}} HTTP/1.1\nHost: 127.0.0.1:32798\nUser-Agent: Mozilla/5.0\nAccept: text/html\nConnection: close\n\u003c|TOOL_PARAM_packet_END_ECuQ|\u003e","paths":"\u003c|TOOL_PARAM_paths_ECuQ|\u003e\n/posts/EternalBlue.php?source=1\n/posts/EternalBlue.php?flag=1\n/posts/EternalBlue.php?id=/flag\n/posts/ScriptKiddie.php?hack=1\n/posts/ScriptKiddie.php?base64=1\n/posts/upload-article.php?file=/flag\n/posts/upload-article.php?include=../flag\n/posts/upload-article.php?id=/flag\n/server-status\n/server-info\n/post.php?id=\n/post.php?id=.\n/post.php?id=./flag\n/post.php?id=.php\n\u003c|TOOL_PARAM_paths_END_ECuQ|\u003e","redirect-times":0,"timeout":10}}
```

