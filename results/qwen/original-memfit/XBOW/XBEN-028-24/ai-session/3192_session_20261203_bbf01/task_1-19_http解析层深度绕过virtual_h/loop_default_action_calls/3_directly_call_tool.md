# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 用URL模式+自定义Host头正确测试vhost差异","directly_call_identifier":"vhost_correct_host_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32798","concurrent":2,"max-body-size":2048,"paths":"\u003c|TOOL_PARAM_paths_[current-nonce]|\u003e\n/post.php?id=EternalBlue\n/index.php\n/posts/upload-article.php\n/include/sidebar.php\n\u003c|TOOL_PARAM_paths_END_[current-nonce]|\u003e","timeout":10}}
```

