# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 浏览器不可用，改用curl跟随重定向获取WordPress页面内容

## Params

```json
{"@action":"require_tool","human_readable_thought":"浏览器不可用，改用curl跟随重定向获取WordPress页面内容","identifier":"require_bash_curl","next_movements":[{"content":"使用curl/bash绕过301跳转获取WordPress首页内容与入口点","id":"browser_crawl_wordpress","op":"doing"}],"tool_require_payload":"bash"}
```

