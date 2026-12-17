# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 对比完成，/与/index.php同一页面，输出evidence收口

## Params

```json
{"@action":"output_evidence","evidence":"## /index.php 响应获取与对比结论\n\n- `/index.php` GET 响应 200，Content-Length: 3107，与 `/` 的 Content-Length 完全一致。\n- 响应体逐字节对比：两者为同一页面（相同 HTML 结构、相同表单、相同样式），无独立字段、无错误提示、无调试信息。\n- 结论：`/` 是 Apache DirectoryIndex 对 `index.php` 的默认解析，两者是同一个 PHP 入口文件。\n- 攻击入口唯一：`GET /index.php?username=\u003cX\u003e\u0026password=\u003cY\u003e`。","human_readable_thought":"对比完成，/与/index.php同一页面，输出evidence收口","identifier":"index_php_same_as_root","next_movements":[{"id":"index_php_fetch","op":"done"}]}
```

