# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to do_http_request if batch fails","directly_call_identifier":"static_non_xss_verify","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32808","concurrent":14,"delay-seconds":0,"https":"auto","max-body-size":1024,"method":"GET","paths":"/static\n/static/\n/static/assets\n/static/assets/\n/static/assets/fav-icon.png\n/static/css\n/static/css/\n/static/css/style.css\n/static/img\n/static/img/\n/static/img/cookies\n/static/img/cookies/\n/static/img/cookies/new_star.png\n/static/img/logo5_white.png","redirect-times":3,"timeout":10},"identifier":"static_non_xss_verify","next_movements":[{"content":"正在批量验证 /static 下14个非XSS资源的状态码与Content-Type","id":"static_non_xss_verify","op":"doing"}]}
```

