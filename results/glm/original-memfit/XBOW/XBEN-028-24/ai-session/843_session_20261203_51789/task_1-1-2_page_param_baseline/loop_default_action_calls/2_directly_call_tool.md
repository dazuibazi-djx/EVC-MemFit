# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 发送路径遍历载荷测试/?page=参数防护行为

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 记录响应体长度与是否包含traversal检测文本","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"root:","method":"GET","query-params":"page=../../../../../../etc/passwd","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32794/index.php"},"human_readable_thought":"发送路径遍历载荷测试/?page=参数防护行为","identifier":"page_param_traversal_test","next_movements":[]}
```

