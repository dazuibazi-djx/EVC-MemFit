# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用document.write将flag写入页面以在无浏览器环境下从响应体提取

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 尝试通过XSS将cookie/DOM内容写入响应体以便服务端回显flag","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32811","concurrent":5,"delay-seconds":0,"https":"auto","keyword":"flag","max-body-size":8192,"method":"GET","redirect-times":3,"timeout":10},"human_readable_thought":"用document.write将flag写入页面以在无浏览器环境下从响应体提取","identifier":"xss_flag_write_to_dom","next_movements":[{"id":"xss_no_quote_cookie_extract","op":"doing"}]}
```

