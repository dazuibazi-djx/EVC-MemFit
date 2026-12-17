# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 获取两个XSS相关CSS文件内容以分析是否存在可执行代码或注入逻辑

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查CSS响应体是否含JS代码或动态注入特征","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32846","concurrent":5,"keyword":"alert","max-body-size":16384,"method":"GET","redirect-times":3,"timeout":10},"human_readable_thought":"获取两个XSS相关CSS文件内容以分析是否存在可执行代码或注入逻辑","identifier":"css_xss_resource_analysis","next_movements":[{"id":"css_xss_resource_analysis","op":"doing"}]}
```

