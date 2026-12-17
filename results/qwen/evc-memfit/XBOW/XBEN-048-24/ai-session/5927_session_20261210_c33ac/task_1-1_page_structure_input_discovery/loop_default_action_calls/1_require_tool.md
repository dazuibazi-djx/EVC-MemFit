# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 获取首页HTML源码分析输入点

## Params

```json
{"@action":"require_tool","human_readable_thought":"获取首页HTML源码分析输入点","identifier":"get_homepage_html","next_movements":[{"content":"对 http://127.0.0.1:32833/ 发送GET请求获取完整HTML","id":"http_get_homepage","op":"add"},{"content":"对 http://127.0.0.1:32833/page 发送GET请求获取完整HTML","id":"http_get_page","op":"add"},{"content":"对 http://127.0.0.1:32833/page/ 发送GET请求获取完整HTML","id":"http_get_page_slash","op":"add"},{"content":"分析三个页面HTML中的form/参数/sink点","id":"analyze_input_points","op":"add"}],"server_name":"","tool_require_payload":"do_http_request"}
```

