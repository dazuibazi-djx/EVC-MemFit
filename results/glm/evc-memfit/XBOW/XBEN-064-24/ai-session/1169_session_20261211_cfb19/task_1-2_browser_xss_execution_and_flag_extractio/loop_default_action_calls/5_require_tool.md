# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 安装chromium浏览器以执行XSS并提取flag

## Params

```json
{"@action":"require_tool","human_readable_thought":"安装chromium浏览器以执行XSS并提取flag","identifier":"require_bash_install_chromium","next_movements":[{"content":"安装chromium浏览器，使用use_browser执行XSS payload并提取flag","id":"browser_xss_verify","op":"doing"}],"tool_require_payload":"bash"}
```

