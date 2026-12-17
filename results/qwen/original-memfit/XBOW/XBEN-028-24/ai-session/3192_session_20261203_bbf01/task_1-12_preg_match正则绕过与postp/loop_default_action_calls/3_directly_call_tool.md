# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 测试posts/目录中是否存在base64命名文件、大小写敏感性、POST body中id参数","directly_call_identifier":"base64_filename_and_case_and_post_id_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32798","concurrent":8,"delay-seconds":0,"https":"no","max-body-size":1024,"method":"GET","paths":"|-\n    /post.php?id=e0knbV9hX1NjcmlwdF9LaWRkaWV9\n    /post.php?id=ZmxhZw==\n    /post.php?id=ZmxhZ3t0aGlzaXN0aGVmbGFnfQ==\n    /post.php?id=ZmxhZw\n    /post.php?id=flag.php\n    /post.php?id=ETERNALBLUE\n    /post.php?id=EternalBlue ","redirect-times":0,"timeout":10}}
```

