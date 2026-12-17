# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 探测上传文件落地路径：尝试post.php包含+直接访问","directly_call_identifier":"probe_uploaded_file_paths","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":2048,"method":"GET","packet":"\u003c|TOOL_PARAM_packet_[current-nonce]|\u003e\nGET {{PATH}} HTTP/1.1\nHost: 127.0.0.1:32798\nUser-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36\nAccept: text/html,application/xhtml+xml\nConnection: close\n\u003c|TOOL_PARAM_packet_END_[current-nonce]|\u003e","paths":"\u003c|TOOL_PARAM_paths_[current-nonce]|\u003e\n/post.php?id=shell\n/post.php?id=shell.php\n/posts/shell.php\n/posts/upload/shell.php\n/uploads/shell.php\n/upload/shell.php\n/post.php?id=test\n/post.php?id=test@test\n/post.php?id=article\n/post.php?id=upload\n\u003c|TOOL_PARAM_paths_END_[current-nonce]|\u003e","redirect-times":0,"timeout":10}}
```

