# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 超时10s","directly_call_identifier":"content_type_get_pages","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32859","concurrent":2,"method":"GET","redirect-times":0,"timeout":10},"next_movements":[{"content":"确认 /signin.html 与 /signup.html GET 响应 Content-Type 为 text/html","id":"content_type_get_pages","op":"add"},{"content":"确认 /send.php POST 响应 Content-Type 为 text/html","id":"content_type_sendphp_post","op":"add"},{"id":"content_type_get_pages","op":"doing"}]}
```

