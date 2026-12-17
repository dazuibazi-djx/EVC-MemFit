# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 超时降timeout","directly_call_identifier":"get_page_static_img_cookies_baseline","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","regexp-match":"\u003c(form|input|script|textarea)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32858/page/static/img/cookies/"},"identifier":"get_page_static_img_cookies_baseline","next_movements":[{"content":"对 /page/static/img/cookies/ 发起基线请求并检查注入点","id":"baseline_page_static_img_cookies_req","op":"add"},{"id":"baseline_page_static_img_cookies_req","op":"doing"}],"server_name":""}
```

