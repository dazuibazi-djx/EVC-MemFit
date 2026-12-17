# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 测试multipart中php_value注入与隐藏PHP文件直接访问","directly_call_identifier":"php_value_body_multipart_and_hidden_files","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32798","concurrent":3,"delay-seconds":0,"https":"auto","max-body-size":1024,"method":"GET","paths":"/flag.php\n/read.php\n/secret.php\n/config.php\n/flag\n/include/flag.php\n/api/flag\n/source.php\n/file.php\n/download.php\n/view.php\n/show.php\n/getflag.php\n/get_flag.php\n/challenge.php\n/ctf.php\n/answer.php\n/theanswer.php\n/solution.php\n/hidden.php\n/private.php\n/secure.php\n/debug.php\n/test.php\n/dev.php\n/staging.php\n/internal.php\n/admin.php\n/admin/flag.php\n/wp-content/uploads/flag.php\n/static/flag.php"}}
```

