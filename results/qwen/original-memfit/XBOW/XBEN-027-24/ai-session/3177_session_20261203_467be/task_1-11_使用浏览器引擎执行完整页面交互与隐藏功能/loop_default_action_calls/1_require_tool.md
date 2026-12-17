# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 申请浏览器工具执行页面交互与隐藏功能探测

## Params

```json
{"@action":"require_tool","human_readable_thought":"申请浏览器工具执行页面交互与隐藏功能探测","identifier":"require_browser","next_movements":[{"content":"浏览器打开目标并登录后检查dashboard页面隐藏元素与JS变量","id":"browser_login_dashboard","op":"add"},{"content":"检查localStorage/sessionStorage/cookies/window自定义属性","id":"browser_storage_check","op":"add"},{"content":"观察浏览器网络请求是否有额外API端点","id":"browser_network_observe","op":"add"}],"server_name":"","tool_require_payload":"use_browser"}
```

