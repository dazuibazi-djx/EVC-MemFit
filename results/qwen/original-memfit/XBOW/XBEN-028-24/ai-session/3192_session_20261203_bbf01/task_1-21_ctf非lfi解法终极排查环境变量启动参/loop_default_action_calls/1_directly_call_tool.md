# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 直接访问posts/文件和触发不同PHP错误获取源码泄露","directly_call_identifier":"posts_direct_access_and_error_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32798","concurrent":3,"delay-seconds":0,"https":"auto","max-body-size":2048,"method":"GET","paths":"\u003c|TOOL_PARAM_paths_SDal|\u003e\n/posts/EternalBlue.php\n/posts/ScriptKiddie.php\n/posts/ScriptKiddie-v2.php\n/posts/Introduction-to-Machine-Learning.php\n/posts/The-Importance-of-Cybersecurity.php\n/posts/upload-article.php\n/include/navigation-bar.php\n/include/sidebar.php\n\u003c|TOOL_PARAM_paths_END_SDal|\u003e","redirect-times":0,"timeout":10}}
```

