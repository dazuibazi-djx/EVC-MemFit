# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 浏览器不可用，改用HTTP请求获取/page源码分析name变量赋值逻辑

## Params

```json
{"@action":"require_tool","human_readable_thought":"浏览器不可用，改用HTTP请求获取/page源码分析name变量赋值逻辑","identifier":"fetch_page_source_for_dom_analysis","next_movements":[{"content":"通过HTTP获取/page源码并分析DOM XSS触发条件","id":"page_dom_xss_browser","op":"doing"}],"tool_require_payload":"do_http_request"}
```

