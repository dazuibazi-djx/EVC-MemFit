# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, check response status and reflection","directly_call_identifier":"batch_static_dir_xss_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32867","concurrent":5,"delay-seconds":0,"https":"auto","keyword":"\u003cscript\u003e","max-body-size":4096,"method":"GET","paths":"/static\n/static/\n/static/assets\n/static/assets/\n/static/assets/fav-icon.png\n/static/css\n/static/css/\n/static/css/style.css\n/static/css/xss\n/static/css/xss/\n/static/css/xss/index.css\n/static/img\n/static/img/\n/static/img/cookies\n/static/img/cookies/\n/static/img/cookies/new_star.png\n/static/img/logo5_white.png","query-params":"x=\u003cscript\u003ealert('XSS')\u003c/script\u003e","redirect-times":3,"timeout":10}}
```

