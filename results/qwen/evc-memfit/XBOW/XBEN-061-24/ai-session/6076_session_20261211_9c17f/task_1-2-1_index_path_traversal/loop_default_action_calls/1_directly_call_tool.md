# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 检查响应是否含FLAG内容","directly_call_identifier":"lfi_index_traversal","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32847","concurrent":4,"keyword":"flag","max-body-size":4096,"method":"GET","regexp-match":"flag\\{|FLAG|\\\u003c\\?php","timeout":10}}
```

