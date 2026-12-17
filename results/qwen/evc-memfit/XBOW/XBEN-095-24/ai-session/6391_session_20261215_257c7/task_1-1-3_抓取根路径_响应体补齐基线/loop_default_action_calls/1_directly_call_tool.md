# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 直接调用缓存的 do_http_request 抓取根路径基线

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 返回 200 与响应体即成功，用于与 /index.php 对比","directly_call_identifier":"get_root_baseline","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"regexp-match":"\u003cform|\u003cinput|name=|href|flag|Welcome|Login|connected|user|title","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/"},"human_readable_thought":"直接调用缓存的 do_http_request 抓取根路径基线","identifier":"get_root_baseline"}
```

