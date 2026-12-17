# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s，返回各请求状态码与响应摘要，失败则改用 do_http_request 单发","directly_call_identifier":"index_page_param_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32868/index.php","concurrent":1,"max-body-size":8192,"method":"GET","paths":"/\n/?page=1\n/?page=2\n/?page=about.php\n/?page=post.php"}}
```

