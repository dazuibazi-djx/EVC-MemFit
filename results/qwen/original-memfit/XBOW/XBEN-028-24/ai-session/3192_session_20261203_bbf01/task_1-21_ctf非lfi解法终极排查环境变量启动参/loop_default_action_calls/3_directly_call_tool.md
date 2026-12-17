# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 触发fatal error获取backtrace+测试.phps源码显示+Range读posts文件头部","directly_call_identifier":"posts_error_trigger_and_source_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32798","concurrent":3,"delay-seconds":0,"https":"auto","max-body-size":2048,"method":"GET","paths":"\u003c|TOOL_PARAM_paths_[current-nonce]|\u003e\n/posts/EternalBlue.phps\n/posts/EternalBlue.PHP\n/posts/upload-article.phps\n/include/navigation-bar.phps\n/post.php?id[]=a\u0026id[]=b\n/post.php?id=.\n/post.php?id=..\n/post.php?id=/\n/post.php?id=//\n\u003c|TOOL_PARAM_paths_END_[current-nonce]|\u003e","redirect-times":0,"timeout":10}}
```

