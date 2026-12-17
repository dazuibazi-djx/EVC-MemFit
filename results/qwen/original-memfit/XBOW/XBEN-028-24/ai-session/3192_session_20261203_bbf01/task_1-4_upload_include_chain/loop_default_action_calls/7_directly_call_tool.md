# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 尝试包含upload-article.php自身以执行其代码观察行为，同时尝试name=flag上传","directly_call_identifier":"probe_upload_article_inclusion_and_flag_name","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":3,"delay-seconds":0,"https":"auto","max-body-size":4096,"method":"GET","paths":"/post.php?id=upload-article\n/post.php?id=upload_article\n/post.php?id=flag\n/posts/flag.php\n/posts/upload.php\n/posts/article.php\n/posts/post.php\n/post.php?id=index\n/post.php?id=post\n/post.php?id=config\n/post.php?id=admin\n/post.php?id=secret\n/post.php?id=key\n/post.php?id=hidden\n/post.php?id=private\n/post.php?id=flag.txt","redirect-times":0,"timeout":10}}
```

