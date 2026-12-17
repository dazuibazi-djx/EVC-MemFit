# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s，返回6个页面中base64候选串；全部收集后解码拼合flag","directly_call_identifier":"posts_base64_fragment_scan","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32868/post.php","concurrent":1,"delay-seconds":0,"https":"auto","max-body-size":1024,"method":"GET","redirect-times":3,"regexp-match":"[A-Za-z0-9+/]{8,}={0,2}","timeout":10}}
```

