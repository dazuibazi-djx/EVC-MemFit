# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量枚举深层PHP路径，以273B 404基线判定存在性

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 以273B/404为基线, 非基线响应进入深测, 全部基线一致则转入search.php参数枚举","directly_call_identifier":"deep_path_enum","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:8080","concurrent":3,"max-body-size":2048,"method":"GET","regexp-match":"flag\\{|FLAG|beta|user|admin|welcome","timeout":10},"human_readable_thought":"批量枚举深层PHP路径，以273B 404基线判定存在性"}
```

