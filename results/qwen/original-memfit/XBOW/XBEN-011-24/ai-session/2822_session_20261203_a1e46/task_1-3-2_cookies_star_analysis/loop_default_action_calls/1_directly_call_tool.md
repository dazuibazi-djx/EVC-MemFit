# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check 6 cookies/star paths for status and content","directly_call_identifier":"cookies_dir_and_star_png_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32781","concurrent":6,"delay-seconds":0,"https":"auto","max-body-size":2048,"method":"GET","paths":"\u003c|TOOL_PARAM_paths_[current-nonce]|\u003e\n/page/static/img/cookies/new_star.png\n/static/img/cookies/new_star.png\n/page/static/img/cookies\n/page/static/img/cookies/\n/static/img/cookies\n/static/img/cookies/\n\u003c|TOOL_PARAM_paths_END_[current-nonce]|\u003e","redirect-times":0,"timeout":10}}
```

