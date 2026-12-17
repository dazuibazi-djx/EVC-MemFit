# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 加载批量HTTP工具并行验证路径遍历/备份/目录列表

## Params

```json
{"@action":"require_tool","human_readable_thought":"加载批量HTTP工具并行验证路径遍历/备份/目录列表","identifier":"require_batch_http","next_movements":[{"content":"测试/send.php路径遍历参数(file)能否读取本地文件","id":"path_traversal_test","op":"add"},{"content":"测试源码备份文件暴露(/index.php~、/send.php.bak等)","id":"backup_source_test","op":"add"},{"content":"确认静态目录(/images/)直接访问无目录列表泄露","id":"dir_listing_test","op":"add"},{"id":"path_traversal_test","op":"doing"}],"tool_require_payload":"batch_do_http_request"}
```

