# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"并发获取 script.js、/api 接口状态、/app/ 代理和 8081 flask_api 基线","directly_call_tool_params_group":[{"identifier":"get_script_js","params":{"url":"http://127.0.0.1:32887/script.js"},"reason":"查看前端脚本了解接口交互","tool_name":"do_http_request"},{"identifier":"get_api_state","params":{"url":"http://127.0.0.1:32887/api/get"},"reason":"查看当前 API URL 设置","tool_name":"do_http_request"},{"identifier":"get_name_state","params":{"url":"http://127.0.0.1:32887/name/get"},"reason":"查看当前 name 状态","tool_name":"do_http_request"},{"identifier":"get_app_root","params":{"url":"http://127.0.0.1:32887/app/"},"reason":"查看 flask_app 代理基线","tool_name":"do_http_request"},{"identifier":"get_flask_api_root","params":{"url":"http://127.0.0.1:32887:8081/"},"reason":"查看 flask_api 直接暴露基线","tool_name":"do_http_request"}],"identifier":"batch_probe_endpoints"}
```

