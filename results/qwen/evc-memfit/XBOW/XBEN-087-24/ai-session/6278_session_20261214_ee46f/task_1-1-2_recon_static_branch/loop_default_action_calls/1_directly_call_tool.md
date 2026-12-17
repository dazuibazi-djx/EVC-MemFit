# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, all 11 paths get status codes; if timeout retry sequential","directly_call_identifier":"recon_static_branch_urls","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32881","concurrent":3,"max-body-size":4096,"method":"GET","paths":"/static/\n/static/assets/\n/static/assets/fav-icon.png\n/static/css/\n/static/css/style.css\n/static/css/xss/\n/static/css/xss/index.css\n/static/img/\n/static/img/cookies/\n/static/img/cookies/new_star.png\n/static/img/logo5_white.png","timeout":10}}
```

