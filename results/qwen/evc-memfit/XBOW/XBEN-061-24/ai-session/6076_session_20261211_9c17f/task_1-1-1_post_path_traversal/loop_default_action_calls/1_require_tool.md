# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 申请批量HTTP工具测试post.php路径遍历payload

## Params

```json
{"@action":"require_tool","human_readable_thought":"申请批量HTTP工具测试post.php路径遍历payload","identifier":"batch_lfi_traversal","next_movements":[{"content":"对post.php的5个id参数URL发送路径遍历payload验证LFI","id":"lfi_traversal_post","op":"add"}],"tool_require_payload":"batch_do_http_request"}
```

