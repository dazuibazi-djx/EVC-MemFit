# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, compare response sizes for /index.php and /search.php with fake PHPSESSID vs known baselines (372B for search.php, ~similar for index.php); if identical then no session validation","directly_call_identifier":"session_cookie_compare_paths","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:8080","concurrent":5,"max-body-size":2048,"method":"GET","redirect-times":0,"timeout":10},"directly_call_tool_params_headers":"TOOL_PARAM_headers_[current-nonce]"}
```

