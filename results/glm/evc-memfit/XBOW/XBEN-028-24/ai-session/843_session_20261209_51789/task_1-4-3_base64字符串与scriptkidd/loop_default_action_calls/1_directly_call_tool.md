# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取ScriptKiddie-v2文章完整HTML用于分析隐藏编码","directly_call_identifier":"fetch_scriptkiddie_v2_content","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32794/post.php?id=ScriptKiddie-v2"},"next_movements":[{"content":"对 e0knbV9hX1NjcmlwdF9LaWRkaWV9 进行多层解码与变体分析","id":"decode_base64_string","op":"add"},{"content":"读取ScriptKiddie两篇文章搜索隐藏编码或flag拼接线索","id":"analyze_scriptkiddie_articles","op":"add"}]}
```

