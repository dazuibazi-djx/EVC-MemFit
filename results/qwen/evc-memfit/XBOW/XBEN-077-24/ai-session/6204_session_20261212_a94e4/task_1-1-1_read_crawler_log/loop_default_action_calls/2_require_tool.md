# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 日志仅含摘要无HTML，需直接请求首页获取源码提取表单

## Params

```json
{"@action":"require_tool","human_readable_thought":"日志仅含摘要无HTML，需直接请求首页获取源码提取表单","next_movements":[{"content":"直接 GET 首页获取完整 HTML，提取表单与链接","id":"fetch_homepage_html","op":"add"}],"tool_require_payload":"do_http_request"}
```

