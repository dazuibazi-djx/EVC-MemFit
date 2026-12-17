# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 安装Chromium浏览器以支持use_browser工具验证XSS

## Params

```json
{"@action":"require_tool","human_readable_thought":"安装Chromium浏览器以支持use_browser工具验证XSS","identifier":"install_chromium_browser","next_movements":[{"content":"使用bash安装Chromium/Chrome浏览器，确保use_browser工具可正常调用","id":"install_chromium_env","op":"add"},{"content":"浏览器安装成功后，使用use_browser打开实体编码Payload页面验证alert('XSS')弹窗并提取flag","id":"verify_xss_with_browser","op":"add"}],"tool_require_payload":"bash"}
```

