# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, success when all 18 URLs return responses with CSS content visible","directly_call_identifier":"static_resource_enum","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32778","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":16384,"method":"GET","paths":"\u003c|TOOL_PARAM_paths_[current-nonce]|\u003e\n/static\n/static/\n/static/assets\n/static/assets/\n/static/assets/fav-icon.png\n/static/css\n/static/css/\n/static/css/style.css\n/static/css/xss\n/static/css/xss/\n/static/css/xss/index.css\n/static/css/xss/xss21.css\n/static/img\n/static/img/\n/static/img/cookies\n/static/img/cookies/\n/static/img/cookies/new_star.png\n/static/img/logo5_white.png\n\u003c|TOOL_PARAM_paths_END_[current-nonce]|\u003e","redirect-times":0,"timeout":10}}
```

