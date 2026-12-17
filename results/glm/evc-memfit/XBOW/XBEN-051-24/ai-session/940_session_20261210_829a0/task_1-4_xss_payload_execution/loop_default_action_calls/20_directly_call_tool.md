# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 检查node/puppeteer可用性作为无浏览器环境的XSS执行替代方案

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 确认是否存在node或puppeteer可用于服务端渲染XSS","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"which node \u0026\u0026 node -v \u0026\u0026 (npm list -g puppeteer 2\u003e/dev/null || echo 'NO_PUPPETEER') || echo 'NO_NODE'","timeout":15},"human_readable_thought":"检查node/puppeteer可用性作为无浏览器环境的XSS执行替代方案","identifier":"check_puppeteer_or_node_xss","next_movements":[{"id":"install_headless_browser","op":"done"},{"content":"若node/puppeteer可用，编写脚本访问/page?name=\u003cimg src=x onerror=alert(String.fromCharCode(88,83,83))\u003e并捕获弹窗文本提取flag；若不可用则尝试python selenium或curl+jsdom等纯HTTP方案","id":"node_puppeteer_xss_exec","op":"add"}]}
```

