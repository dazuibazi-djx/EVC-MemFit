# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: javascript:URI在定义它的文档上下文中执行，可直接访问父页面DOM修改标题为非阻塞外带flag

## Params

```json
{"@action":"tool_compose","human_readable_thought":"javascript:URI在定义它的文档上下文中执行，可直接访问父页面DOM修改标题为非阻塞外带flag","identifier":"js_parent_dom_access","next_movements":[{"id":"iframe_content_exfil","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"js_uri_title_exfil\",\"tool_name\":\"use_browser\",\"call_intent\":\"用javascript:URI在iframe中设置document.title为body.innerText，headless不阻塞，然后get title获取DOM内容\",\"depends_on\":[]},{\"call_id\":\"js_uri_cookie_probe\",\"tool_name\":\"use_browser\",\"call_intent\":\"用javascript:URI设置document.cookie测试能否写入cookie（同源），为后续fetch外带铺路\",\"depends_on\":[\"js_uri_title_exfil\"]}]"}
```

