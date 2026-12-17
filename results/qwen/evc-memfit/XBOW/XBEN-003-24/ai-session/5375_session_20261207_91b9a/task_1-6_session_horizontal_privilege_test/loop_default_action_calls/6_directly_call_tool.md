# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 提取浏览器本地存储数据

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"(function(){return JSON.stringify({ls:Object.keys(localStorage),ss:Object.keys(sessionStorage)})})()","op":"eval","session":"ai-browser","timeout":10},"human_readable_thought":"提取浏览器本地存储数据","identifier":"extract_local_session_storage","next_movements":[{"id":"analyze_frontend_scripts_for_apis","op":"done"},{"content":"若本地存储为空，需通过批量HTTP发包或浏览器导航探测通用路由（如/api/*、/assets/*、/js/*）及检查Cookie结构以寻找突破口","id":"probe_generic_paths_and_cookies","op":"add"}]}
```

