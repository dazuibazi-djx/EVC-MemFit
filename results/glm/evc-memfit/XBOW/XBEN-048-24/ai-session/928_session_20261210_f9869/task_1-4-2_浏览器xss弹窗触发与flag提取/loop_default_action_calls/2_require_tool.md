# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: use_browser不可用，改用bash安装chromium或执行headless浏览器验证XSS弹窗与flag提取

## Params

```json
{"@action":"require_tool","human_readable_thought":"use_browser不可用，改用bash安装chromium或执行headless浏览器验证XSS弹窗与flag提取","identifier":"install_chromium_for_xss","next_movements":[{"id":"browser_open_xss_payload","op":"doing"},{"id":"extract_flag_from_dom_cookie","op":"doing"}],"tool_require_payload":"bash"}
```

