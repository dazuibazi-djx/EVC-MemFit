# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 7条编码payload全部完成，过滤画像已建立，关闭子任务

## Params

```json
{"@action":"finish","human_readable_thought":"7条编码payload全部完成，过滤画像已建立，关闭子任务","identifier":"finish_encoding_probe","next_movements":[{"content":"使用use_browser加载 http://127.0.0.1:32831/page?name=%3Csvg+onload%3Dalert%28%27XSS%27%29%3E 验证alert('XSS')实际执行并提取flag","id":"browser_verify_svg_xss","op":"add"}],"server_name":""}
```

