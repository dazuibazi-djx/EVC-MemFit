# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 探测LFI入口点基线响应与防护行为

## Params

```json
{"@action":"require_tool","human_readable_thought":"探测LFI入口点基线响应与防护行为","identifier":"require_http_for_lfi_probe","next_movements":[{"content":"采集 /post.php?id=ScriptKiddie.php 正常基线响应","id":"baseline_normal_post","op":"add"},{"content":"尝试 /post.php?id=/FLAG.php 直接绝对路径包含","id":"probe_direct_flag_path","op":"add"},{"content":"尝试 /post.php?id=../FLAG.php 相对路径遍历","id":"probe_traversal_flag","op":"add"},{"content":"尝试 php://filter base64 编码读取 FLAG","id":"probe_php_filter","op":"add"},{"content":"探测 /?page= 参数是否存在文件包含行为","id":"probe_page_param","op":"add"}],"tool_require_payload":"do_http_request"}
```

